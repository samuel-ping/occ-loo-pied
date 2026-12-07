const MONTHS = [
	'Jan',
	'Feb',
	'Mar',
	'Apr',
	'May',
	'Jun',
	'Jul',
	'Aug',
	'Sep',
	'Oct',
	'Nov',
	'Dec'
] as const;

const NUMBER_FORMATTER = new Intl.NumberFormat('en-US');

export function parseDateOnly(value: string): Date {
	const [year, month, day] = value.split('-').map(Number);
	return new Date(Date.UTC(year, month - 1, day));
}

export function formatShortDate(value?: string): string {
	if (!value) return '—';
	const date = parseDateOnly(value);
	return `${MONTHS[date.getUTCMonth()]} ${date.getUTCDate()}`;
}

export function formatLongDate(value?: string): string {
	if (!value) return '—';
	const date = parseDateOnly(value);
	return `${MONTHS[date.getUTCMonth()]} ${date.getUTCDate()}, ${date.getUTCFullYear()}`;
}

export function formatRange(start?: string, end?: string): string {
	if (!start || !end) return '—';

	const startDate = parseDateOnly(start);
	const endDate = parseDateOnly(end);
	const startMonth = MONTHS[startDate.getUTCMonth()];
	const endMonth = MONTHS[endDate.getUTCMonth()];

	if (startDate.getUTCFullYear() === endDate.getUTCFullYear()) {
		if (start === end) {
			return `${startMonth} ${startDate.getUTCDate()}, ${endDate.getUTCFullYear()}`;
		}
		return `${startMonth} ${startDate.getUTCDate()} – ${endMonth} ${endDate.getUTCDate()}, ${endDate.getUTCFullYear()}`;
	}

	return `${startMonth} ${startDate.getUTCDate()}, ${startDate.getUTCFullYear()} – ${endMonth} ${endDate.getUTCDate()}, ${endDate.getUTCFullYear()}`;
}

export function formatMonthYear(value?: string): string {
	if (!value) return '—';
	const date = parseDateOnly(value);
	return `${MONTHS[date.getUTCMonth()]} ${date.getUTCFullYear()}`;
}

export function formatMonthRange(start?: string, end?: string): string {
	if (!start || !end) return '—';
	return `${formatMonthYear(start)} – ${formatMonthYear(end)}`;
}

export function formatNumber(value?: number | null): string {
	if (value == null || Number.isNaN(value)) return '—';
	return NUMBER_FORMATTER.format(value);
}

export function formatPerDay(value?: number | null): string {
	if (value == null || Number.isNaN(value)) return '—';
	return value.toFixed(1);
}

export function formatDays(value?: number | null): string {
	if (value == null || Number.isNaN(value)) return '—';
	return Number.isInteger(value) ? `${value}d` : `${value.toFixed(1)}d`;
}

export function formatDurationSeconds(value?: number | null): string {
	if (value == null || Number.isNaN(value)) return '—';

	const totalSeconds = Math.max(0, Math.round(value));
	const hours = Math.floor(totalSeconds / 3600);
	const minutes = Math.floor(totalSeconds / 60) % 60;
	const seconds = totalSeconds % 60;

	if (hours > 0) return `${hours}h ${minutes}m`;
	return `${minutes}m ${seconds.toString().padStart(2, '0')}s`;
}

export function formatElapsed(milliseconds: number): string {
	const totalSeconds = Math.max(0, Math.floor(milliseconds / 1000));
	const hours = Math.floor(totalSeconds / 3600);
	const minutes = Math.floor(totalSeconds / 60) % 60;
	const seconds = totalSeconds % 60;

	if (hours > 0) return `${hours}h ${minutes}m`;
	return `${minutes}m ${seconds.toString().padStart(2, '0')}s`;
}

export function formatClock(date: Date | undefined, timeZone: string): string {
	if (!date || Number.isNaN(date.getTime())) return '—';

	try {
		return new Intl.DateTimeFormat('en-US', {
			hour: '2-digit',
			minute: '2-digit',
			hour12: false,
			timeZone
		}).format(date);
	} catch {
		return new Intl.DateTimeFormat('en-US', {
			hour: '2-digit',
			minute: '2-digit',
			hour12: false
		}).format(date);
	}
}

export function rangeCaption(range: string): string {
	switch (range) {
		case '7d':
			return 'Last 7 days';
		case '30d':
			return 'Last 30 days';
		case '90d':
			return 'Last 90 days';
		default:
			return 'All time';
	}
}
