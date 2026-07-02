package handlers

import (
	"dblogapi/db" // Change in here: import your generated sqlc package
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Change in here: add custom response struct for clean JSON output
type PercentSSNV2VerboseResponse struct {
	ProductCode    string  `json:"productCode"`
	ProductName    string  `json:"productName"`
	FlavorName     string  `json:"flavorName"`
	Aim            float64 `json:"aim"`
	SUMTotalWeight float64 `json:"SUM_totalWeight"`
	SUMTotalCases  int64   `json:"SUM_totalCases"`
	SUMTotalBags   int64   `json:"SUM_totalBags"`
}

// GetPercentSSNV2Verbose handles the API request using sqlc
func GetPercentSSNV2Verbose(queries *db.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			LineIds            string `json:"lineIds"`
			WasteCategoryTypes string `json:"wasteCategoryTypes"`
			From               string `json:"from"`
			To                 string `json:"to"`
			Shift8             string `json:"shift8"`
			Shift12            string `json:"shift12"`
		}

		// Parse JSON payload
		if r.Body != nil {
			err := json.NewDecoder(r.Body).Decode(&req)
			if err != nil {
				log.Printf("Failed to parse JSON payload: %v", err)
				http.Error(w, "Failed to parse JSON payload: "+err.Error(), http.StatusBadRequest)
				return
			}
		}

		// Parse time parameters
		fromTime, err := time.Parse("2006-01-02 15:04:05", req.From)
		if err != nil {
			log.Printf("Failed to parse 'from' time: %v", err)
			http.Error(w, "Invalid 'from' time format", http.StatusBadRequest)
			return
		}

		toTime, err := time.Parse("2006-01-02 15:04:05", req.To)
		if err != nil {
			log.Printf("Failed to parse 'to' time: %v", err)
			http.Error(w, "Invalid 'to' time format", http.StatusBadRequest)
			return
		}

		// Execute query using sqlc generated method
		results, err := queries.GetPercentSSNV2Verbose(r.Context(), db.GetPercentSSNV2VerboseParams{
			LineIds:            req.LineIds,
			WasteCategoryTypes: req.WasteCategoryTypes,
			// FromTime:           fromTime,
			FromTime: pgtype.Timestamp{Time: fromTime, Valid: true},
			ToTime:   pgtype.Timestamp{Time: toTime, Valid: true},
			Shift8:   req.Shift8,
			Shift12:  req.Shift12,
		})
		if err != nil {
			log.Printf("Failed to execute query: %v", err)
			http.Error(w, "Failed to execute query: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Change in here: handle empty result set
		if len(results) == 0 {
			http.Error(w, "No data found", http.StatusNotFound)
			return
		}

		// Change in here: select only the last row
		lastRow := results[len(results)-1]

		// aimVal, _ := strconv.ParseFloat(lastRow.Aim.String, 64)
		// weightVal, _ := strconv.ParseFloat(lastRow.SUMTotalWeight.String, 64)
		// casesVal, _ := strconv.ParseInt(lastRow.SUMTotalCases.String, 10, 64)
		// bagsVal, _ := strconv.ParseInt(lastRow.SUMTotalBags.String, 10, 64)

		aimF, _ := lastRow.Aim.Float64Value()
		aimVal := aimF.Float64

		weightF, _ := lastRow.SUMTotalWeight.Float64Value()
		weightVal := weightF.Float64

		casesI, _ := lastRow.SUMTotalCases.Int64Value()
		casesVal := casesI.Int64

		bagsI, _ := lastRow.SUMTotalBags.Int64Value()
		bagsVal := bagsI.Int64

		// Change in here: return single object instead of array
		response := PercentSSNV2VerboseResponse{
			ProductCode:    lastRow.ProductCode.String,
			ProductName:    lastRow.ProductName.String,
			FlavorName:     lastRow.FlavorName.String,
			Aim:            aimVal,
			SUMTotalWeight: weightVal,
			SUMTotalCases:  casesVal,
			SUMTotalBags:   bagsVal,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}
