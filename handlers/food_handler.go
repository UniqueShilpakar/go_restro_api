
package handlers

import (
    "encoding/json"
    "net/http"
    "restro-backend/models"
    "strconv"
    "strings"
)

var foods []models.Food

//Reuseable JSON response function 
func writeJSON(w http.ResponseWriter, statusCode int, response models.ApiResponse){
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(response)
}


//reuseable error response
func writeError(w http.ResponseWriter, statusCode int, message string){
    writeJSON(w, statusCode, models.ApiResponse{
        Success: false,
        Message: message,
    })
}

//main food handler
//-----------------------------------------------------------------
func FoodHandler(w http.ResponseWriter, r *http.Request) {

    // GET: Retrieve all foods
    //====================================================================
    if r.Method == http.MethodGet && r.URL.Path == "/foods" {

      writeJSON(w, http.StatusOK, models.ApiResponse{
        Success: true,
        Message: "foods recieved succesfully",
        Data: foods,
      })
        return
    }

    // GET: Retrieve food by ID
    //------------------------------------------------------------------
    if r.Method == http.MethodGet && r.URL.Path != "/foods" {

        parts := strings.Split(r.URL.Path, "/")

        if len(parts) != 3 || parts[1] != "foods" {
            http.Error(w, "Invalid URL", http.StatusBadRequest)
            return
        }

        id, err := strconv.Atoi(parts[2])

        if err != nil || id <= 0 {
            http.Error(w, "Invalid food ID", http.StatusBadRequest)
            return
        }

        for _, food := range foods {

            if food.ID == id {
                writeJSON(w, http.StatusOK, models.ApiResponse{
                    Success: true,
                    Message: "food retreived succesfully",
                    Data: food,
                })
                return
            }
        }

        writeError(w, http.StatusNotFound, "Food not found")
        return
    }

    // POST: Create new food
    //***************************************************************************
    if r.Method == http.MethodPost && r.URL.Path == "/foods" {

        var food models.Food

        err := json.NewDecoder(r.Body).Decode(&food)

        if err != nil {
            http.Error(w, "Invalid JSON", http.StatusBadRequest)
            return
        }

        if food.Name == "" || food.Price <= 0 {
            http.Error(w, "Invalid food details", http.StatusBadRequest)
            return
        }

        food.ID = len(foods) + 1
        foods = append(foods, food)

        writeJSON(w, http.StatusOK, models.ApiResponse{
            Success: true,
            Message: "food created succesfully",
            Data: food,
        })
        return
    }

	//put method
	//*************************************************************
	if r.Method == http.MethodPut{
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) != 3 || parts[1] != "foods"{
			http.Error(w, "invalid url", http.StatusBadRequest)
			return
		}
		id, err := strconv.Atoi(parts[2])
		if err != nil || id <= 0 {
			http.Error(w, "invalid food id", http.StatusBadRequest)
			return
		}
		var updatedFood models.Food
		err = json.NewDecoder(r.Body).Decode(&updatedFood)

		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if updatedFood.Name == "" ||
		updatedFood.Price <= 0 ||
		updatedFood.Category == "" {
			http.Error(w, "invalid food details", http.StatusBadRequest)
			return
		}

		for i, food := range foods{
			if food.ID == id {
				updatedFood.ID = id
				foods[i] = updatedFood
				
                
                writeJSON(w, http.StatusOK,models.ApiResponse{
                    Success: true,
                    Message: "food updated sucesfully",
                    Data: updatedFood,
                })
				return
			}
		}
		http.Error(w, "food not found", http.StatusNotFound)
		return
	}

    //Patch handeling
    //***************************************************************
    if r.Method == http.MethodPatch {
        parts := strings.Split(r.URL.Path, "/")
        if len(parts) != 3 || parts[1] != "foods"{
            http.Error(w, "invalid URL", http.StatusBadRequest)
            return
        }
        id, err := strconv.Atoi(parts[2])
        if err != nil || id <=0 {
            http.Error(w, "invalid food id", http.StatusBadRequest)
            return
        }
        var update models.UpdateFood

        err = json.NewDecoder(r.Body).Decode(&update)
        if err != nil {
            http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
        }
        for i, food := range foods{
            if food.ID == id {

                //updating only the fields provided
                if update.Name != nil {
                    if *update.Name == ""{
                       http.Error(w, "Food name cannot be empty", http.StatusBadRequest)
						return
                    }
                    foods[i].Name = *update.Name
                }
                if update.Price != nil {
                    if *update.Price <= 0 {
                        http.Error(w, "Food price must be greater than zero", http.StatusBadRequest)
						return
                    }
                    foods[i].Price = *update.Price
                }
                if update.Category != nil {
					if *update.Category == "" {
						http.Error(w, "Food category cannot be empty", http.StatusBadRequest)
						return
					}
					foods[i].Category = *update.Category
				}
               writeJSON(w, http.StatusOK, models.ApiResponse{
                Success: true,
                Message: "food partially updated succesfully",
                Data: foods[i],
               })
				return 
            }
        }
    }

    http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}
