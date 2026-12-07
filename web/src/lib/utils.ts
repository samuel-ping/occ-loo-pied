import { OCCUPIED_API_URL, METRICS_API_URL } from './constants';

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

interface usagesByDayResponse {
	usagesByDay: usageByDayMetric[];
	leastUsagesInADay: number;
	mostUsagesInADay: number;
}

export interface usageByDayMetric {
	date: string;
	timesUsed: number;
}

export async function usagesByDay(): Promise<usagesByDayResponse> {
	const res = await fetch(METRICS_API_URL + '/usagesByDay');
	if (!res.ok) {
		throw new Error(`Response status: ${res.status}`);
	}

	const json = await res.json();

	return {
		usagesByDay: json.usagesByDay.map((u: any) => ({
			date: u.date,
			timesUsed: u.timesUsed
		})),
		leastUsagesInADay: json.leastUsagesInADay,
		mostUsagesInADay: json.mostUsagesInADay
	};
}

export class stats {
	totalUsages: number = 0;
	duration: durationStats = {
		total: -1,
		longest: {
			id: '',
			duration: -1,
			startTime: new Date(),
			endTime: new Date()
		},
		average: -1.0
	};
}

export interface durationStats {
	total: number;
	longest: metric;
	average: number;
}

export async function getStats(): Promise<stats> {
	const res = await fetch(METRICS_API_URL + '/stats');
	if (!res.ok) {
		throw new Error(`Response status: ${res.status}`);
	}

	const json = await res.json();

	json.stats.duration.longest.startTime = new Date(json.stats.duration.longest.startTime);
	json.stats.duration.longest.endTime = new Date(json.stats.duration.longest.endTime);

	return json.stats;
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
