package service

var _ = (*AuditService).StalledPlans
var _ = (*AuditService).EventAge
var _ = (*Catalog).Retire
var _ = (*Dispatch).ActiveForInstrument
var _ = NewHealthService
var _ = (*Planning).Cancel
var _ = (*Planning).ExpireStale
var _ = (*ReviewService).DueSoon
var _ = (*SummaryService).OutstandingInstrumentIDs
var _ = (*TimelineService).Kinds
var _ = (*TimelineService).LatestDetail
