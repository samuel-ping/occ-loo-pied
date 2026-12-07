package db

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	// mongodb keywords
	UNSET = "$unset"
	SET   = "$set"

	// fields
	ID_FIELD          = "_id"
	START_TIME_FIELD  = "startTime"
	END_TIME_FIELD    = "endTime"
	DURATION_FIELD    = "duration"
	STATUS_FIELD      = "status"
	REVIEWED_AT_FIELD = "reviewedAt"

	// statuses
	STATUS_OPEN    = "open"
	STATUS_CLOSED  = "closed"
	STATUS_CLEARED = "cleared"
)

type Metric struct {
	Id         bson.ObjectID  `json:"id" bson:"_id"`
	StartTime  *time.Time     `json:"startTime" bson:"startTime"`
	EndTime    *time.Time     `json:"endTime" bson:"endTime,omitempty"`
	Duration   *time.Duration `json:"duration,omitempty" bson:"duration"`
	Status     string         `json:"status" bson:"status"`
	ReviewedAt *time.Time     `json:"reviewedAt,omitempty" bson:"reviewedAt,omitempty"`
}
