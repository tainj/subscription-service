package dto

type CreateSubscriptionRequest struct {
	ServiceName string  `json:"service_name" binding:"required" example:"Spotify Premium"`
	Price       int     `json:"price" binding:"required,gt=0" example:"599"`
	UserID      string  `json:"user_id" binding:"required" example:"3fa85f64-5717-4562-b3fc-2c963f66afa6"`
	StartDate   string  `json:"start_date" binding:"required" example:"01-2026"`
	EndDate     *string `json:"end_date,omitempty" example:"12-2026"`
}

type CreateSubscriptionResponse struct {
	ID          string  `json:"id" example:"7d2f5e6f-6ce0-4f19-9c88-1d57d4d7a6a1"`
	ServiceName string  `json:"service_name" example:"Spotify Premium"`
	Price       int     `json:"price" example:"599"`
	UserID      string  `json:"user_id" example:"3fa85f64-5717-4562-b3fc-2c963f66afa6"`
	StartDate   string  `json:"start_date" example:"01-2026"`
	EndDate     *string `json:"end_date,omitempty" example:"12-2026"`
}

type GetSubscriptionRequest struct {
	ID string `uri:"id" binding:"required,uuid"`
}

type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty" example:"Spotify Premium"`
	Price       *int    `json:"price,omitempty" binding:"omitempty,gt=0" example:"699"`
	StartDate   *string `json:"start_date,omitempty" example:"02-2026"`
	EndDate     *string `json:"end_date,omitempty" example:"12-2026"`
}

type UpdateSubscriptionResponse struct {
	ID          string  `json:"id" example:"7d2f5e6f-6ce0-4f19-9c88-1d57d4d7a6a1"`
	ServiceName string  `json:"service_name" example:"Spotify Premium"`
	Price       int     `json:"price" example:"699"`
	UserID      string  `json:"user_id" example:"3fa85f64-5717-4562-b3fc-2c963f66afa6"`
	StartDate   string  `json:"start_date" example:"02-2026"`
	EndDate     *string `json:"end_date,omitempty" example:"12-2026"`
}

type DeleteSubscriptionRequest struct {
	ID string `uri:"id" binding:"required,uuid"`
}

type DeleteSubscriptionResponse struct {
	ID string `json:"id" example:"7d2f5e6f-6ce0-4f19-9c88-1d57d4d7a6a1"`
}

type GetSubscriptionResponse struct {
	ID          string  `json:"id" example:"7d2f5e6f-6ce0-4f19-9c88-1d57d4d7a6a1"`
	ServiceName string  `json:"service_name" example:"Spotify Premium"`
	Price       int     `json:"price" example:"599"`
	UserID      string  `json:"user_id" example:"3fa85f64-5717-4562-b3fc-2c963f66afa6"`
	StartDate   string  `json:"start_date" example:"01-2026"`
	EndDate     *string `json:"end_date,omitempty" example:"12-2026"`
}

type ListSubscriptionsRequest struct {
	UserID      string `form:"user_id" binding:"omitempty,uuid" example:"3fa85f64-5717-4562-b3fc-2c963f66afa6"`
	ServiceName string `form:"service_name" example:"Spotify Premium"`
	StartFrom   string `form:"start_from" example:"01-2026"`
	StartTo     string `form:"start_to" example:"12-2026"`
	Limit       int    `form:"limit" binding:"omitempty,min=1,max=100" example:"20"`
	Offset      int    `form:"offset" binding:"omitempty,min=0" example:"0"`
}

type ListSubscriptionsResponse struct {
	Items  []GetSubscriptionResponse `json:"items"`
	Total  int                       `json:"total" example:"2"`
	Limit  int                       `json:"limit" example:"20"`
	Offset int                       `json:"offset" example:"0"`
}

type GetSubscriptionSummaryRequest struct {
	UserID      string `form:"user_id" binding:"omitempty,uuid" example:"3fa85f64-5717-4562-b3fc-2c963f66afa6"`
	ServiceName string `form:"service_name" example:"Spotify Premium"`
	From        string `form:"from" binding:"required" example:"01-2026"`
	To          string `form:"to" binding:"required" example:"12-2026"`
}

type GetSubscriptionSummaryResponse struct {
	Total    int    `json:"total" example:"2397"`
	Currency string `json:"currency" example:"RUB"`
	From     string `json:"from" example:"01-2026"`
	To       string `json:"to" example:"12-2026"`
}
