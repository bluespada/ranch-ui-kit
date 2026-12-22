package main

import "github.com/bluespada/ranch-ui-kit/components/chart"

// issue is one row of the issues table.
type issue struct {
	ID       string
	Title    string
	Culprit  string
	Events   int
	Users    int
	LastSeen string
	Age      int
	Status   string
}

// issues are the error groups the Issues page lists.
var issues = []issue{
	{ID: "WEB-7K2", Title: "TypeError: Cannot read properties of undefined (reading 'price')", Culprit: "CheckoutSummary.tsx", Events: 4820, Users: 1240, LastSeen: "2m ago", Age: 2, Status: "unresolved"},
	{ID: "WEB-4A9", Title: "TimeoutError: request to /api/cart timed out after 5000ms", Culprit: "api/client.ts", Events: 912, Users: 318, LastSeen: "14m ago", Age: 14, Status: "unresolved"},
	{ID: "WEB-1Q8", Title: "ChunkLoadError: Loading chunk 42 failed", Culprit: "router/lazy.ts", Events: 204, Users: 96, LastSeen: "1h ago", Age: 60, Status: "unresolved"},
	{ID: "WEB-9C3", Title: "ResizeObserver loop completed with undelivered notifications", Culprit: "layout/panel.tsx", Events: 148, Users: 77, LastSeen: "3h ago", Age: 180, Status: "ignored"},
	{ID: "WEB-2M5", Title: "AbortError: The user aborted a request", Culprit: "search/useQuery.ts", Events: 71, Users: 41, LastSeen: "5h ago", Age: 300, Status: "resolved"},
	{ID: "WEB-8D1", Title: "RangeError: Maximum call stack size exceeded", Culprit: "charts/options.ts", Events: 12, Users: 9, LastSeen: "1d ago", Age: 1440, Status: "resolved"},
}

// rangeLabels are the time ranges of the segmented control.
var rangeLabels = [...]string{"24h", "7d", "14d", "30d"}

// rangeStats are the issue page numbers shown for each time range.
type rangeStats struct {
	Events    string
	EventsUp  string
	Users     string
	UsersUp   string
	CrashFree string
	CrashUp   string
}

// statsByRange are the issue page numbers indexed by the selected range.
var statsByRange = [...]rangeStats{
	{Events: "6.2k", EventsUp: "8.4%", Users: "1.8k", UsersUp: "4.1%", CrashFree: "99.4%", CrashUp: "0.2%"},
	{Events: "41.7k", EventsUp: "12.4%", Users: "9.6k", UsersUp: "7.3%", CrashFree: "99.1%", CrashUp: "0.4%"},
	{Events: "79.3k", EventsUp: "19.8%", Users: "17.2k", UsersUp: "11.5%", CrashFree: "98.8%", CrashUp: "0.6%"},
	{Events: "162k", EventsUp: "24.1%", Users: "33.8k", UsersUp: "16.2%", CrashFree: "98.5%", CrashUp: "0.9%"},
}

// eventSpark is the label-free trend inside the Events card.
var eventSpark = []chart.Bar{
	{Value: 14}, {Value: 18}, {Value: 16}, {Value: 24},
	{Value: 21}, {Value: 27}, {Value: 19}, {Value: 23},
}

// endpointLatency feeds the performance bar chart.
var endpointLatency = []chart.Bar{
	{Label: "cart", Value: 412},
	{Label: "checkout", Value: 388},
	{Label: "search", Value: 264},
	{Label: "orders", Value: 121},
	{Label: "user", Value: 96},
}

// requestsPerMinute feeds the performance column chart.
var requestsPerMinute = []chart.Bar{
	{Label: "09", Value: 14},
	{Label: "10", Value: 18},
	{Label: "11", Value: 16},
	{Label: "12", Value: 24},
	{Label: "13", Value: 21},
	{Label: "14", Value: 27},
	{Label: "15", Value: 19},
	{Label: "16", Value: 23},
}

// release is one row of the releases list.
type release struct {
	Version   string
	At        string
	NewIssues int
	Resolved  int
}

// releases are the recent deploys of the project.
var releases = []release{
	{Version: "web@2024.9.4", At: "2h ago", NewIssues: 1, Resolved: 3},
	{Version: "web@2024.9.3", At: "1d ago", NewIssues: 4, Resolved: 6},
	{Version: "web@2024.9.2", At: "3d ago", NewIssues: 0, Resolved: 2},
	{Version: "web@2024.9.1", At: "6d ago", NewIssues: 2, Resolved: 5},
	{Version: "web@2024.9.0", At: "9d ago", NewIssues: 7, Resolved: 1},
}
