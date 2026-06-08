package savings

import (
	"go-mifos-demo/internal/portfolio/savings/handler"
	"net/http"
)

func RegisterRoutes() {

	handler := handler.NewHandler()

	http.HandleFunc(
		"POST /savings",
		handler.CreateSavings,
	)

	http.HandleFunc(
		"GET /savings",
		handler.GetAllSavings,
	)

	http.HandleFunc(
		"GET /savings/{id}",
		handler.GetSavingsByID,
	)
}
