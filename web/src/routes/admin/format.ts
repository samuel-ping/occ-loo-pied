const TIME_ZONE = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';

export const TWO_HOURS_NS = 2 * 60 * 60 * 1e9;
export const PAGE_SIZE = 20;

const dateFormatter = new Intl.DateTimeFormat('en-US', {
	month: 'short',
	day: 'numeric',
	year: 'numeric',
	timeZone: TIME_ZONE
});

const shortDateFormatter = new Intl.DateTimeFormat('en-US', {
	month: 'short',
	day: 'numeric',
	timeZone: TIME_ZONE
});

const timeFormatter = new Intl.DateTimeFormat('en-US', {
	hour: '2-digit',
	minute: '2-digit',
	hour12: false,
	timeZone: TIME_ZONE
});

export function timeZoneLabel(): string {
	return TIME_ZONE;
}

export function formatDate(date?: Date): string {
	if (!date || Number.isNaN(date.getTime())) return '—';
	return dateFormatter.format(date);
}

export function formatShortDate(date?: Date): string {
	if (!date || Number.isNaN(date.getTime())) return '—';
	return shortDateFormatter.format(date);
}

export function formatTime(date?: Date): string {
	if (!date || Number.isNaN(date.getTime())) return '—';
	return timeFormatter.format(date);
}

export function formatTimestamp(date?: Date): string {
	if (!date || Number.isNaN(date.getTime())) return '—';
	return `${formatDate(date)} · ${formatTime(date)}`;
}

export function formatTimeRange(start?: Date, end?: Date): string {
	if (!start || !end) return '—';
	return `${formatTime(start)} – ${formatTime(end)}`;
}

export function formatUpdated(date?: Date): string {
	if (!date || Number.isNaN(date.getTime())) return '—';
	return formatTime(date);
}

export function formatDurationNs(duration?: number | null): string {
	if (duration == null || Number.isNaN(duration)) return '—';

	const totalSeconds = Math.max(0, Math.round(duration / 1e9));
	const hours = Math.floor(totalSeconds / 3600);
	const minutes = Math.floor(totalSeconds / 60) % 60;
	const seconds = totalSeconds % 60;

	if (hours > 0) return `${hours}h ${minutes}m`;
	if (minutes > 0) return `${minutes}m ${seconds.toString().padStart(2, '0')}s`;
	return `${seconds}s`;
}

export function formatOverageNs(duration?: number | null): string {
	if (duration == null || Number.isNaN(duration)) return '—';

	const totalSeconds = Math.max(0, Math.round((duration - TWO_HOURS_NS) / 1e9));
	const hours = Math.floor(totalSeconds / 3600);
	const minutes = Math.floor(totalSeconds / 60) % 60;

	if (hours > 0) return `${hours}h ${minutes}m`;
	if (minutes > 0) return `${minutes}m`;
	return `${totalSeconds}s`;
}

export function formatRelativeTime(date: Date | undefined, now: Date): string {
	if (!date || Number.isNaN(date.getTime())) return '—';

	const elapsedSeconds = Math.max(0, Math.floor((now.getTime() - date.getTime()) / 1000));
	if (elapsedSeconds < 60) return 'just now';

	const minutes = Math.floor(elapsedSeconds / 60);
	if (minutes < 60) return `${minutes}m ago`;

	const hours = Math.floor(minutes / 60);
	if (hours < 24) return `${hours}h ago`;

	const days = Math.floor(hours / 24);
	if (days < 7) return `${days}d ago`;

	return formatDate(date);
}
