package reporter

import (
	"fmt"
	"strings"
	"time"

	"dynamodb-comparison/internal/executor"
)

// Reporter defines the interface for displaying comparison results
type Reporter interface {
	PrintResults(results *executor.ComparisonResults)
}

// reporter implements Reporter
type reporter struct{}

// NewReporter creates a new reporter instance
func NewReporter() Reporter {
	return &reporter{}
}

// PrintResults displays the comparison results in a formatted table
func (r *reporter) PrintResults(results *executor.ComparisonResults) {
	if results == nil || len(results.Results) == 0 {
		fmt.Println("No results to display")
		return
	}

	fmt.Println("\n" + strings.Repeat("=", 120))
	fmt.Println("DynamoDB Single Table vs Multi-Table Design Comparison")
	fmt.Println(strings.Repeat("=", 120))

	// Print table header
	fmt.Printf("\n%-40s | %-15s | %-15s | %-12s | %-12s | %-12s\n",
		"Query Pattern",
		"Single Table",
		"Multi-Table",
		"Time Diff",
		"Single RCU",
		"Multi RCU")
	fmt.Println(strings.Repeat("-", 120))

	// Print each query result
	for _, result := range results.Results {
		r.printQueryResult(result)
	}

	fmt.Println(strings.Repeat("=", 120))
	fmt.Println("\nNotes:")
	fmt.Println("  • Time Diff: Positive % means single table is faster, negative % means multi-table is faster")
	fmt.Println("  • DynamoDB Local returns 0 for consumed capacity metrics")
	fmt.Println("  • Run against AWS DynamoDB to see actual RCU consumption")
	fmt.Println()
}

// printQueryResult prints a single query result row with formatting
func (r *reporter) printQueryResult(result executor.QueryResult) {
	// Format times
	singleTimeStr := formatDuration(result.SingleTableTime)
	multiTimeStr := formatDuration(result.MultiTableTime)

	// Calculate time difference percentage
	timeDiff := calculatePercentageDiff(
		result.SingleTableTime.Microseconds(),
		result.MultiTableTime.Microseconds(),
	)
	timeDiffStr := formatPercentage(timeDiff)

	// Format RCUs
	singleRCUStr := formatRCU(result.SingleTableRCU)
	multiRCUStr := formatRCU(result.MultiTableRCU)

	// Print the row
	fmt.Printf("%-40s | %-15s | %-15s | %-12s | %-12s | %-12s",
		result.QueryName,
		singleTimeStr,
		multiTimeStr,
		timeDiffStr,
		singleRCUStr,
		multiRCUStr)

	// Add winner indicator
	winner := determineWinner(result)
	if winner != "" {
		fmt.Printf(" ← %s", winner)
	}

	fmt.Println()
}

// formatDuration formats a duration for display
func formatDuration(d time.Duration) string {
	if d < time.Microsecond {
		return fmt.Sprintf("%dns", d.Nanoseconds())
	} else if d < time.Millisecond {
		return fmt.Sprintf("%.2fµs", float64(d.Microseconds()))
	} else if d < time.Second {
		return fmt.Sprintf("%.2fms", float64(d.Microseconds())/1000.0)
	}
	return fmt.Sprintf("%.2fs", d.Seconds())
}

// formatRCU formats RCU value for display
func formatRCU(rcu float64) string {
	if rcu == 0 {
		return "0.00"
	}
	return fmt.Sprintf("%.2f", rcu)
}

// formatPercentage formats a percentage difference
func formatPercentage(diff float64) string {
	if diff > 0 {
		return fmt.Sprintf("+%.1f%%", diff)
	} else if diff < 0 {
		return fmt.Sprintf("%.1f%%", diff)
	}
	return "0.0%"
}

// calculatePercentageDiff calculates percentage difference
// Positive means single table is better (faster/less RCU)
// Negative means multi-table is better
func calculatePercentageDiff(singleValue, multiValue int64) float64 {
	if multiValue == 0 {
		return 0
	}
	return ((float64(multiValue) - float64(singleValue)) / float64(multiValue)) * 100
}

// determineWinner determines which approach is more efficient for this query
func determineWinner(result executor.QueryResult) string {
	singleTime := result.SingleTableTime.Microseconds()
	multiTime := result.MultiTableTime.Microseconds()

	// Consider single table winner if it's at least 5% faster
	timeDiff := calculatePercentageDiff(singleTime, multiTime)

	if timeDiff > 5 {
		return "✓ Single Table Faster"
	} else if timeDiff < -5 {
		return "✓ Multi-Table Faster"
	}

	// If times are similar, check RCU (if available)
	if result.SingleTableRCU > 0 || result.MultiTableRCU > 0 {
		if result.SingleTableRCU < result.MultiTableRCU {
			return "✓ Single Table More Efficient"
		} else if result.MultiTableRCU < result.SingleTableRCU {
			return "✓ Multi-Table More Efficient"
		}
	}

	return "≈ Similar Performance"
}
