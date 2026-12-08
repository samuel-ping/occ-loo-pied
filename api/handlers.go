package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/samuel-ping/occ-loo-pied/internal/db"
	"github.com/samuel-ping/occ-loo-pied/internal/ntfy"
	"github.com/samuel-ping/occ-loo-pied/internal/stats"
	"github.com/samuel-ping/occ-loo-pied/internal/utils"
	"github.com/samuel-ping/occ-loo-pied/web"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const (
	DEFAULT_STATS_TIME_ZONE = "America/New_York"
	STATS_TIME_ZONE_ENV     = "STATS_TIME_ZONE"
)

var occupancy occupancyState

func homeHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// source: https://www.liip.ch/en/blog/embed-sveltekit-into-a-go-binary
		fs := http.FS(web.GetSvelteFs())

		path := strings.TrimPrefix(r.URL.Path, "/")
		_, err := fs.Open(path)
		if errors.Is(err, os.ErrNotExist) {
			path = fmt.Sprintf("%s.html", path)
		}
		r.URL.Path = path

		http.FileServer(fs).ServeHTTP(w, r)
	})
}

func getOccupiedHandler(w http.ResponseWriter, _ *http.Request) {
	occupied, occupiedStartTime := occupancy.Snapshot()

	w.Header().Set("Content-Type", "text/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(
		occupiedResponse{
			Occupied:          occupied,
			OccupiedStartTime: occupiedStartTime,
		},
	)
}

func setOccupiedHandler(w http.ResponseWriter, r *http.Request, mongoClient *db.MongoClient, ntfyClient *ntfy.Client) {
	var req setOccupiedRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		log.Printf("Error decoding request: %v\n", err)
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	log.Printf("Setting occupied state: occupied=%t\n", req.Occupied)

	if req.Occupied {
		startTime := occupancy.SetOccupied(time.Now())
		log.Printf("Bathroom occupied since %s\n", startTime.Format(time.RFC3339))
	} else {
		endTime := time.Now()
		startTime := occupancy.SetUnoccupied()
		switch {
		case startTime == nil:
			// Nothing to record: the matching "occupied" update was never seen.
			log.Println("Warning: received unoccupied update with no recorded start time; skipping metric")
		default:
			if err := mongoClient.AddOccupiedMetric(startTime, &endTime); err != nil {
				log.Printf("Error adding occupied metric: %v\n", err)
			} else {
				log.Printf(
					"Recorded occupancy metric: %s -> %s (%s)\n",
					startTime.Format(time.RFC3339),
					endTime.Format(time.RFC3339),
					endTime.Sub(*startTime).Round(time.Second),
				)
			}
		}
	}

	occupied, occupiedStartTime := occupancy.Snapshot()

	// send notification
	ntfyClient.SendOccupationNotification(occupied)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(
		occupiedResponse{
			Occupied:          occupied,
			OccupiedStartTime: occupiedStartTime,
		},
	)
}

func getMetricsHandler(w http.ResponseWriter, r *http.Request, client *db.MongoClient) {
	pageParam := r.URL.Query().Get("page")
	page, err := strconv.Atoi(pageParam)
	if err != nil {
		log.Printf("error parsing page number: %v\n", err)
		http.Error(w, "error parsing page number", http.StatusBadRequest)
		return
	}
	itemsPerPageParam := r.URL.Query().Get("itemsPerPage")
	itemsPerPage, err := strconv.Atoi(itemsPerPageParam)
	if err != nil {
		log.Printf("error parsing items per page number: %v\n", err)
		http.Error(w, "error parsing page number", http.StatusBadRequest)
		return
	}

	skip := (page - 1) * itemsPerPage
	log.Printf("Fetching metrics: page=%d itemsPerPage=%d skip=%d\n", page, itemsPerPage, skip)

	totalDocuments, err := client.DocumentCount()
	if err != nil {
		log.Printf("error getting document count: %v\n", err)
		http.Error(w, "Error getting document count", http.StatusInternalServerError)
		return
	}

	totalPages := int(math.Ceil(float64(totalDocuments) / float64(itemsPerPage)))
	if totalPages > 0 && page > totalPages {
		log.Println("requested page number exceeds page count")
		http.Error(w, "Requested page number exceeds page count", http.StatusBadRequest)
		return
	}

	metrics, err := client.GetMetrics(int64(skip), int64(itemsPerPage))
	if err != nil {
		log.Printf("Error getting metrics from db: %v\n", err)
		http.Error(w, "Error getting metrics", http.StatusInternalServerError)
		return
	}

	var nextPage *int
	if page+1 <= totalPages {
		nextPage = utils.IntPtr(page + 1)
	}

	var prevPage *int
	if page-1 >= 1 {
		prevPage = utils.IntPtr(page - 1)
	}

	w.Header().Set("Content-Type", "text/json")
	w.WriteHeader(http.StatusOK)
	log.Printf("Returning %d metrics (page %d of %d, %d total)\n", len(metrics), page, totalPages, totalDocuments)
	json.NewEncoder(w).Encode(
		getMetricsResponse{
			Metrics: metrics,
			Pagination: Pagination{
				TotalItems: totalDocuments,
				Page:       page,
				TotalPages: totalPages,
				NextPage:   nextPage,
				PrevPage:   prevPage,
			},
		},
	)
}

func clearMetricEndTimeAndDurationHandler(w http.ResponseWriter, r *http.Request, client *db.MongoClient) {
	rawMetricId := r.PathValue("id")
	if len(rawMetricId) == 0 {
		log.Println("No id in path param")
		http.Error(w, "No id in path param", http.StatusBadRequest)
		return
	}

	metricId, err := bson.ObjectIDFromHex(rawMetricId)
	if err != nil {
		log.Printf("error converting id %s to objectId: %v\n", rawMetricId, err)
		http.Error(w, "error converting id to objectId", http.StatusBadRequest)
		return
	}

	if err := client.ClearMetricEndTimeAndDuration(metricId); err != nil {
		log.Printf("Error clearing endTime for metric %s: %v\n", metricId, err)
		http.Error(w, "Error clearing endTime for metric", http.StatusInternalServerError)
		return
	}

	log.Printf("Cleared end time and duration for metric %s\n", metricId)
	w.WriteHeader(http.StatusOK)
}

func reviewMetricHandler(w http.ResponseWriter, r *http.Request, client *db.MongoClient) {
	rawMetricId := r.PathValue("id")
	if len(rawMetricId) == 0 {
		log.Println("No id in path param")
		http.Error(w, "No id in path param", http.StatusBadRequest)
		return
	}

	metricId, err := bson.ObjectIDFromHex(rawMetricId)
	if err != nil {
		log.Printf("error converting id %s to objectId: %v\n", rawMetricId, err)
		http.Error(w, "error converting id to objectId", http.StatusBadRequest)
		return
	}

	var req reviewMetricRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Error decoding review request: %v\n", err)
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	log.Printf("Reviewing metric %s: confirmed=%t\n", metricId, req.Confirmed)
	if err := client.ReviewMetric(metricId, req.Confirmed); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			log.Printf("Metric %s not found for review\n", metricId)
			http.Error(w, "Metric not found", http.StatusNotFound)
			return
		}
		log.Printf("Error reviewing metric %s: %v\n", metricId, err)
		http.Error(w, "Error reviewing metric", http.StatusInternalServerError)
		return
	}

	log.Printf("Reviewed metric %s: confirmed=%t\n", metricId, req.Confirmed)
	w.WriteHeader(http.StatusOK)
}

func deleteMetricHandler(w http.ResponseWriter, r *http.Request, client *db.MongoClient) {
	idToDelete := r.PathValue("id")
	if len(idToDelete) == 0 {
		log.Println("No id in path param")
		http.Error(w, "No id in path param", http.StatusBadRequest)
		return
	}

	metricId, err := bson.ObjectIDFromHex(idToDelete)
	if err != nil {
		log.Printf("error converting id %s to objectId: %v\n", idToDelete, err)
		http.Error(w, "error converting id to objectId", http.StatusBadRequest)
		return
	}

	deleted, err := client.DeleteMetric(metricId)
	if err != nil {
		log.Printf("Error deleting metric %s: %v\n", idToDelete, err)
		http.Error(w, "Error deleting metric", http.StatusInternalServerError)
		return
	}

	if !deleted {
		log.Printf("No metric found to delete with id %s\n", idToDelete)
	} else {
		log.Printf("Deleted metric %s\n", idToDelete)
	}

	w.WriteHeader(http.StatusOK)
}

func getStatsHandler(w http.ResponseWriter, r *http.Request, client *db.MongoClient) {
	metrics, err := client.GetAllMetrics()
	if err != nil {
		log.Printf("Error getting metrics for stats: %v\n", err)
		http.Error(w, "Error getting metrics", http.StatusInternalServerError)
		return
	}

	log.Printf("Computing stats from %d metrics\n", len(metrics))
	visits := make([]stats.Visit, 0, len(metrics))
	for _, metric := range metrics {
		if metric.StartTime == nil {
			continue
		}
		visits = append(visits, stats.Visit{
			Start:    *metric.StartTime,
			Duration: metric.Duration,
		})
	}

	rangeKey := stats.NormalizeRange(r.URL.Query().Get("range"))
	result := stats.Compute(visits, time.Now(), statsLocation(), rangeKey)

	log.Printf(
		"Computed stats for range %s (%s to %s): %d visits, %d timed\n",
		result.Range, result.RangeStart, result.RangeEnd, result.Visits, result.TimedVisits,
	)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

func statsLocation() *time.Location {
	name := os.Getenv(STATS_TIME_ZONE_ENV)
	if name == "" {
		name = DEFAULT_STATS_TIME_ZONE
	}

	location, err := time.LoadLocation(name)
	if err != nil {
		log.Printf("Error loading time zone %s: %v\n", name, err)
		return time.UTC
	}
	return location
}
