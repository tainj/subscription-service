package dto

type APIError struct {
	Code    string `json:"code" example:"invalid_request"`
	Message string `json:"message" example:"request body is invalid"`
}

type APIResponse struct {
	Data  interface{} `json:"data,omitempty"`
	Error *APIError   `json:"error,omitempty"`
}

type CreateSubscriptionAPIResponse struct {
	Data CreateSubscriptionResponse `json:"data"`
}

type ListSubscriptionsAPIResponse struct {
	Data ListSubscriptionsResponse `json:"data"`
}

type GetSubscriptionAPIResponse struct {
	Data GetSubscriptionResponse `json:"data"`
}

type UpdateSubscriptionAPIResponse struct {
	Data UpdateSubscriptionResponse `json:"data"`
}

type DeleteSubscriptionAPIResponse struct {
	Data DeleteSubscriptionResponse `json:"data"`
}

type GetSubscriptionSummaryAPIResponse struct {
	Data GetSubscriptionSummaryResponse `json:"data"`
}
