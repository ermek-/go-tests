package production_order

const (
	Endpoint  = "/ProductionOrder/v1/ProductionOrders"
	Endpoints = Endpoint + "/"
)

type CreateRequest struct {
	Number         *string `json:"number,omitempty"`
	Name           *string `json:"name,omitempty"`
	IsComposite    *bool   `json:"is_composite,omitempty"`
	ProdProcess    *int    `json:"prod_process,omitempty"`
	Count          *int    `json:"count,omitempty"`
	Status         *string `json:"status,omitempty"`
	TimePlanned    *string `json:"time_planned,omitempty"`
	AvailableCount *int    `json:"avaible_count,omitempty"`
	RemainedCount  *int    `json:"remained_count,omitempty"`
	ActualTime     *string `json:"actual_time,omitempty"`
	Material       *string `json:"material,omitempty"`
	Assortment     *string `json:"assortiment,omitempty"`
	Dimensions     *string `json:"dimensions,omitempty"`
	PassedCount    *int    `json:"passed_count,omitempty"`
	Dispatcher     *int    `json:"dispatcher,omitempty"`
}

type Nomenclature struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	IsComposite *bool    `json:"is_composite"`
	ProdProcess int      `json:"prod_process"`
	Count       int      `json:"count"`
	Status      string   `json:"status"`
	Batches     []string `json:"batches"`
}

type CreateResponse struct {
	ID            int            `json:"id"`
	Number        *string        `json:"number"`
	DateGet       *string        `json:"date_get"`
	RequiredDate  *string        `json:"required_date"`
	DateComplete  *string        `json:"date_complite"`
	Priority      *int           `json:"priority"`
	Status        string         `json:"status"`
	Company       *int           `json:"company"`
	Customer      *string        `json:"customer"`
	ClientOrder   *int           `json:"client_order"`
	Nomenclatures []Nomenclature `json:"nomenclatures"`
}
