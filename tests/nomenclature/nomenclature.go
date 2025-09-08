package nomenclature

const (
	Endpoint  = "/Nomenclature/v1/nomenclatures"
	Endpoints = Endpoint + "/"
)

type CreateRequest struct {
	Name           string `json:"name"`
	IsComposite    bool   `json:"is_composite"`
	ProdProcess    int    `json:"prod_process"`
	Count          int    `json:"count"`
	Status         string `json:"status"`
	TimePlanned    string `json:"time_planned"`
	AvailableCount int    `json:"avaible_count"`
	RemainedCount  int    `json:"remained_count"`
	ActualTime     string `json:"actual_time"`
	Material       string `json:"material"`
	Assortment     string `json:"assortiment"`
	Dimensions     string `json:"dimensions"`
	PassedCount    int    `json:"passed_count"`
}

type CreateResponse struct {
	Id                      int         `json:"id"`
	Name                    string      `json:"name"`
	IsComposite             bool        `json:"is_composite"`
	NomenclatureInProcessId int         `json:"nomenclature_in_process_id"`
	ProdProcess             int         `json:"prod_process"`
	Count                   int         `json:"count"`
	Status                  string      `json:"status"`
	TimePlanned             string      `json:"time_planned"`
	AvailableCount          int         `json:"avaible_count"`
	RemainedCount           int         `json:"remained_count"`
	ActualTime              string      `json:"actual_time"`
	Material                string      `json:"material"`
	Assortment              string      `json:"assortiment"`
	Dimensions              string      `json:"dimensions"`
	PassedCount             int         `json:"passed_count"`
	Dispatcher              interface{} `json:"dispatcher"`
}

type GetResponse struct {
	Id                   int    `json:"id"`
	Name                 string `json:"name"`
	ProdProcess          int    `json:"prod_process"`
	IsComposite          bool   `json:"is_composite"`
	Count                int    `json:"count"`
	Status               string `json:"status"`
	TimePlanned          string `json:"time_planned"`
	AvailableCount       int    `json:"avaible_count"`
	RemainedCount        int    `json:"remained_count"`
	ActualTime           string `json:"actual_time"`
	Material             string `json:"material"`
	Assortment           string `json:"assortiment"`
	Dimensions           string `json:"dimensions"`
	PassedCount          int    `json:"passed_count"`
	Priory               string `json:"priory"`
	ClientOrderNumber    string `json:"client_order_number"`
	BatchNumber          string `json:"batch_number"`
	PlanNumber           string `json:"plan_number"`
	TechnologicalProcess string `json:"tecnological_process"`
	Dispatcher           struct {
		Id      int    `json:"id"`
		Surname string `json:"surname"`
	} `json:"dispatcher"`
}
