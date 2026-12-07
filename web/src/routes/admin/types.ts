export type DerivedStatus = 'open' | 'closed' | 'needs_review' | 'cleared';

export type RecordFilter = 'all' | 'needs_review' | 'open';

export interface AdminRecord {
	id: string;
	startTime: Date;
	endTime?: Date;
	duration?: number;
	status: DerivedStatus;
	reviewedAt?: Date;
	isCurrent?: boolean;
}
