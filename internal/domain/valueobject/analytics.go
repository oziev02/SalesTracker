package valueobject

// Analytics represents aggregated analytics data (Value Object)
type Analytics struct {
	Sum         float64
	Avg         float64
	Count       int64
	Median      float64
	Percentile90 float64
}

