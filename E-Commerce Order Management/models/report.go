package models

import "sync"

type ReportSummary struct {
	Mu                  sync.Mutex
	TotalProducts       int
	TotalInventoryValue float64
	TotalOrders         int
	GrandTotalRevenue   float64
}