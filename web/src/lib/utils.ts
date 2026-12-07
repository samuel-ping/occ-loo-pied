import { OCCUPIED_API_URL, METRICS_API_URL, STATS_API_URL } from './constants';

interface occupiedResponse {
	occupied: boolean;
	occupiedStartTime?: Date;
}

export async function getOccupied(): Promise<occupiedResponse> {
	const res = await fetch(OCCUPIED_API_URL, { cache: 'no-store' });
	if (!res.ok) {
		throw new Error(`Response status: ${res.status}`);
	}

	const json = await res.json();
	return {
		occupied: json.occupied,
		occupiedStartTime: json.occupiedStartTime ? new Date(json.occupiedStartTime) : undefined
	};
}

export async function setOccupied(occupied: boolean): Promise<occupiedResponse> {
	const res = await fetch(OCCUPIED_API_URL, {
		method: 'PUT',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ occupied })
	});
	if (!res.ok) {
		throw new Error(`Response status: ${res.status}`);
	}

	const json = await res.json();
	return {
		occupied: json.occupied,
		occupiedStartTime: json.occupiedStartTime ? new Date(json.occupiedStartTime) : undefined
	};
}

export async function toggleOccupied(occupied: boolean): Promise<occupiedResponse> {
	return setOccupied(!occupied);
}

interface metricsResponse {
	metrics: metric[];
	pagination: pagination;
}

export interface metric {
	id: string;
	startTime: Date;
	endTime?: Date;
	duration?: number;
	status?: metricStatus;
	reviewedAt?: Date;
}

export type metricStatus = 'open' | 'closed' | 'cleared' | '';

export class pagination {
	totalItems: number = 0;
	page: number = 1;
	totalPages: number = 0;
	nextPage?: number = 2;
	prevPage?: number;
}

export async function getMetrics(page: number, itemsPerPage: number): Promise<metricsResponse> {
	const params = new URLSearchParams({
		page: page.toString(),
		itemsPerPage: itemsPerPage.toString()
	});
	const res = await fetch(METRICS_API_URL + '?' + params);
	if (!res.ok) {
		throw new Error(`Response status: ${res.status}`);
	}

	const json = await res.json();

	let paginationDetails = new pagination();
	paginationDetails.totalItems = json.pagination.totalItems;
	paginationDetails.page = json.pagination.page;
	paginationDetails.totalPages = json.pagination.totalPages;
	paginationDetails.nextPage = json.pagination.nextPage;
	paginationDetails.prevPage = json.pagination.prevPage;

	return {
		metrics: json.metrics.map((m: any) => ({
			id: m.id,
			startTime: new Date(m.startTime),
			endTime: m.endTime ? new Date(m.endTime) : undefined,
			duration: m.duration ?? undefined,
			status: m.status ?? '',
			reviewedAt: m.reviewedAt ? new Date(m.reviewedAt) : undefined
		})),
		pagination: paginationDetails
	};
}

export async function reviewMetric(id: string, confirmed: boolean) {
	const url = METRICS_API_URL + '/' + id + '/review';
	const res = await fetch(url, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ confirmed })
	});
	if (!res.ok) {
		throw new Error(`Response status: ${res.status}`);
	}
}

export async function clearMetricEndTimeAndDuration(id: string) {
	const url = METRICS_API_URL + '/' + id + '/endTimeAndDuration';
	const res = await fetch(url, {
		method: 'DELETE'
	});
	if (!res.ok) {
		throw new Error(`Response status: ${res.status}`);
	}
}

export async function deleteMetric(id: string) {
	const url = METRICS_API_URL + '/' + id;
	const res = await fetch(url, {
		method: 'DELETE'
	});
	if (!res.ok) {
		throw new Error(`Response status: ${res.status}`);
	}
}

export type StatsRange = '7d' | '30d' | '90d' | 'all';

export interface StatsBucket {
	label: string;
	count: number;
}

export interface StatsHabit {
	currentStreakDays: number;
	longestStreakDays: number;
	longestGapDays: number;
	averageGapDays: number;
	visits: number;
	days: number;
	perDay: number;
	firstVisit?: string;
}

export interface StatsHeatmap {
	start: string;
	end: string;
	visits: number;
	perDay: number;
	counts: number[];
}

export interface StatsData {
	timeZone: string;
	generatedAt: string;
	range: StatsRange;
	rangeStart: string;
	rangeEnd: string;

	visits: number;
	timedVisits: number;
	withoutDuration: number;
	overTwoHours: number;
	perDay: number;

	totalSeconds: number;
	averageSeconds: number;
	medianSeconds: number;
	longestSeconds: number;
	longestStart?: string;
	shortestSeconds: number;
	shortestStart?: string;

	durationBuckets: StatsBucket[];

	byHour: number[];
	byWeekday: number[];
	peakHour: number;
	peakHourCount: number;
	peakWeekday: number;
	peakWeekdayCount: number;
	weekdayPerDay: number;
	weekendPerDay: number;

	habit: StatsHabit;
	heatmap: StatsHeatmap;
}

export async function getStats(range: StatsRange): Promise<StatsData> {
	const params = new URLSearchParams({ range });
	const res = await fetch(STATS_API_URL + '?' + params, { cache: 'no-store' });
	if (!res.ok) {
		throw new Error(`Response status: ${res.status}`);
	}

	return res.json();
}

export interface timeSince {
	hours: number;
	minutes: number;
	seconds: number;
	milliseconds: number;
}

/**
 * Calculates time elapsed since thenDate in hours, minutes, and seconds.
 * @param thenDate the date to calculate the time since from
 * @returns the amount of time since the input date in hours, minutes, and seconds
 */
export function timeSince(thenDate: Date): timeSince {
	const elapsedMs = Math.max(0, Date.now() - thenDate.getTime());
	const totalSeconds = Math.floor(elapsedMs / 1000);

	return {
		hours: Math.floor(totalSeconds / 3600),
		minutes: Math.floor(totalSeconds / 60) % 60,
		seconds: totalSeconds % 60,
		milliseconds: Math.floor(elapsedMs) % 1000 // usually isn't used
	};
}

/**
 * Converts time elapsed in nanoseconds to hours, minutes, and seconds.
 * @param duration time elapsed in nanoseconds
 * @returns time elapsed in hours, minutes, and seconds
 */
export function nanosecondsToTimeSince(duration: number): timeSince {
	const totalMilliseconds = Math.max(0, duration / 1e6);
	const totalSeconds = Math.floor(totalMilliseconds / 1000);

	return {
		hours: Math.floor(totalSeconds / 3600),
		minutes: Math.floor(totalSeconds / 60) % 60,
		seconds: totalSeconds % 60,
		milliseconds: Math.floor(totalMilliseconds) % 1000
	};
}
