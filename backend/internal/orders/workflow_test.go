package orders

import (
	"slices"
	"testing"
)

func TestWorkflowStages(t *testing.T) {
	stages := []string{
		"created", "received", "matching", "offer_review", "invoice_pending",
		"invoice_issued", "invoice_paid", "awaiting_delivery", "delivered",
	}
	for index := 1; index < len(stages); index++ {
		stage := stages[index]
		t.Run(stage, func(t *testing.T) {
			workflow := (Detail{Summary: Summary{Stage: stage}}).Workflow()
			if !slices.Equal(workflow.CompletedStages, stages[:index]) {
				t.Errorf("completed stages = %v, want %v", workflow.CompletedStages, stages[:index])
			}
			if index == len(stages)-1 {
				if workflow.NextStage != nil {
					t.Errorf("delivered order has next stage %q", *workflow.NextStage)
				}
			} else if want := stages[index+1]; workflow.NextStage == nil || *workflow.NextStage != want {
				t.Errorf("next stage mismatch for %q, want %q", stage, want)
			}
		})
	}
}

func TestWorkflowAvailableActions(t *testing.T) {
	for _, test := range []struct {
		name          string
		stage         string
		processed     int64
		total         int64
		invoiceIssued bool
		want          []string
	}{
		{name: "matching", stage: "matching", processed: 1, total: 2},
		{name: "offer review", stage: "offer_review", processed: 2, total: 2, want: []string{"approve_offer", "return_for_matching"}},
		{name: "incomplete offer", stage: "offer_review", processed: 1, total: 2},
		{name: "empty offer", stage: "offer_review"},
		{name: "offer already invoiced", stage: "offer_review", processed: 2, total: 2, invoiceIssued: true, want: []string{"download_invoice"}},
		{name: "invoice in preparation", stage: "invoice_pending", processed: 2, total: 2, want: []string{"issue_invoice"}},
		{name: "issued invoice", stage: "invoice_issued", processed: 2, total: 2, invoiceIssued: true, want: []string{"download_invoice"}},
		{name: "invoice file unavailable", stage: "invoice_issued", processed: 2, total: 2},
		{name: "invoice after delivery", stage: "delivered", processed: 2, total: 2, invoiceIssued: true, want: []string{"download_invoice"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			workflow := (Detail{
				Summary:          Summary{Stage: test.stage},
				ProcessedCount:   test.processed,
				TotalCount:       test.total,
				HasIssuedInvoice: test.invoiceIssued,
			}).Workflow()
			if workflow.AvailableActions == nil || !slices.Equal(workflow.AvailableActions, test.want) {
				t.Errorf("available actions = %#v, want %v", workflow.AvailableActions, test.want)
			}
		})
	}
}
