package orders

import "slices"

const (
	stageMatching       = "matching"
	stageOfferReview    = "offer_review"
	stageInvoicePending = "invoice_pending"
	stageInvoiceIssued  = "invoice_issued"
)

var workflowStages = [...]string{
	"created", // Already complete when the portal receives the order.
	"received",
	stageMatching,
	stageOfferReview,
	stageInvoicePending,
	stageInvoiceIssued,
	"invoice_paid",
	"awaiting_delivery",
	"delivered",
}

type Workflow struct {
	CompletedStages  []string `json:"completedStages"`
	NextStage        *string  `json:"nextStage"`
	AvailableActions []string `json:"availableActions"`
}

func (d Detail) Workflow() Workflow {
	workflow := Workflow{CompletedStages: []string{}, AvailableActions: []string{}}
	if current := slices.Index(workflowStages[:], d.Stage); current >= 0 {
		workflow.CompletedStages = append(workflow.CompletedStages, workflowStages[:current]...)
		if current+1 < len(workflowStages) {
			next := workflowStages[current+1]
			workflow.NextStage = &next
		}
	}

	offerComplete := d.TotalCount > 0 && d.ProcessedCount == d.TotalCount
	if canReviewOffer(d.Stage, offerComplete, d.HasIssuedInvoice) {
		workflow.AvailableActions = append(workflow.AvailableActions, "approve_offer", "return_for_matching")
	}
	// An order approved before the PDF generation was introduced can finish invoicing on retry.
	if d.Stage == stageInvoicePending && offerComplete && !d.HasIssuedInvoice {
		workflow.AvailableActions = append(workflow.AvailableActions, "issue_invoice")
	}
	if d.HasIssuedInvoice {
		workflow.AvailableActions = append(workflow.AvailableActions, "download_invoice")
	}
	return workflow
}

func canReviewOffer(stage string, complete, hasIssuedInvoice bool) bool {
	return stage == stageOfferReview && complete && !hasIssuedInvoice
}
