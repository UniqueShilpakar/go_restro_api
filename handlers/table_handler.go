package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"restro-backend/database"
	"restro-backend/models"
	"strconv"
	"strings"
)

//table handles table API request
func TableHandler(w http.ResponseWriter, r *http.Request) {

    if r.URL.Path != "/tables" && r.URL.Path != "/tables/" {
        if r.Method == http.MethodGet {
            getTableByID(w, r)
            return
        }
    }

    switch r.Method {
    case http.MethodPost:
        createTable(w, r)
        return

    case http.MethodGet:
        getTables(w, r)
        return
	
	case http.MethodPatch:
    	updateTable(w, r)
    	return

    default:
        writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
        return
    }
}

//creating a new resturant table
//==============================================================
func createTable(w http.ResponseWriter, r *http.Request){
	var table models.ResturantTable

	err := json.NewDecoder(r.Body).Decode(&table)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if table.TableNumber <= 0 || table.Capacity <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid table Number or capacity")
		return
	}
	table.Status = "available"
result, err := database.DB.Exec(
    `INSERT INTO restaurant_tables
    (table_number, capacity, status)
    VALUES (?, ?, ?)`,
    table.TableNumber,
    table.Capacity,
    table.Status,
)
if err != nil {
    fmt.Println("CREATE TABLE ERROR:", err)

    writeError(
        w,
        http.StatusInternalServerError,
        "Failed to create table",
    )
    return
}
	id, err := result.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to get table ID")
		return
	}
	table.ID = int(id)
		writeJSON(w, http.StatusCreated, models.ApiResponse{
		Success: true,
		Message: "Restaurant table created successfully",
		Data:    table,
	})
}

//retrieve all resturant tables
func getTables(w http.ResponseWriter, r *http.Request){
	rows, err := database.DB.Query(`
		SELECT id, table_number, capacity, status
		FROM restaurant_tables
		ORDER BY table_number ASC
	`)
if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve tables")
		return
	}

	defer rows.Close()

	var tables []models.ResturantTable

	for rows.Next() {

		var table models.ResturantTable

		err := rows.Scan(
			&table.ID,
			&table.TableNumber,
			&table.Capacity,
			&table.Status,
		)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to read tables")
			return
		}

		tables = append(tables, table)
	}

	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to read tables")
		return
	}

	writeJSON(w, http.StatusOK, models.ApiResponse{
		Success: true,
		Message: "Tables retrieved successfully",
		Data:    tables,
	})
}

func getTableByID(w http.ResponseWriter, r *http.Request){
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 3 {
		writeError(w, http.StatusBadRequest, "Invalid table URL")
		return
	}
	id, err := strconv.Atoi(parts[2])
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid table ID")
		return
	}
	var table models.ResturantTable

	 err = database.DB.QueryRow(`
        SELECT id, table_number, capacity, status
        FROM restaurant_tables
        WHERE id = ?
    `, id).Scan(
        &table.ID,
        &table.TableNumber,
        &table.Capacity,
        &table.Status,
    )
if err != nil {
	if err == sql.ErrNoRows{
		writeError(w, http.StatusNotFound, "Table not Found")
		return
	}
	writeError(w, http.StatusInternalServerError, "Failed to retreive table")
	return
}
writeJSON(w, http.StatusOK, models.ApiResponse{
	Success: true,
	Message: "Table retreived sucessfully",
	Data: table,
})
}
//patch
//====================================================
func updateTable(w http.ResponseWriter, r *http.Request) {

    parts := strings.Split(r.URL.Path, "/")

    if len(parts) != 3 {
        writeError(w, http.StatusBadRequest, "Invalid table URL")
        return
    }

    id, err := strconv.Atoi(parts[2])
    if err != nil || id <= 0 {
        writeError(w, http.StatusBadRequest, "Invalid table ID")
        return
    }

    var update models.UpdateTable

    err = json.NewDecoder(r.Body).Decode(&update)
    if err != nil {
        writeError(w, http.StatusBadRequest, "Invalid JSON")
        return
    }

    var currentTable models.ResturantTable

    err = database.DB.QueryRow(`
        SELECT id, table_number, capacity, status
        FROM restaurant_tables
        WHERE id = ?
    `, id).Scan(
        &currentTable.ID,
        &currentTable.TableNumber,
        &currentTable.Capacity,
        &currentTable.Status,
    )

    if err == sql.ErrNoRows {
        writeError(w, http.StatusNotFound, "Table not found")
        return
    }

    if err != nil {
        writeError(w, http.StatusInternalServerError, "Failed to retrieve table")
        return
    }

    if update.Capacity == nil && update.Status == nil {
        writeError(w, http.StatusBadRequest, "No fields provided for update")
        return
    }

    if update.Capacity != nil {
        if *update.Capacity <= 0 {
            writeError(w, http.StatusBadRequest, "Capacity must be greater than zero")
            return
        }

        currentTable.Capacity = *update.Capacity
    }

    if update.Status != nil {
        validStatuses := map[string]bool{
            "available": true,
            "occupied":  true,
            "reserved":  true,
        }

        if !validStatuses[*update.Status] {
            writeError(w, http.StatusBadRequest, "Invalid table status")
            return
        }

        currentTable.Status = *update.Status
    }

    _, err = database.DB.Exec(`
        UPDATE restaurant_tables
        SET capacity = ?, status = ?
        WHERE id = ?
    `,
        currentTable.Capacity,
        currentTable.Status,
        id,
    )

    if err != nil {
        writeError(w, http.StatusInternalServerError, "Failed to update table")
        return
    }

    writeJSON(w, http.StatusOK, models.ApiResponse{
        Success: true,
        Message: "Table updated successfully",
        Data:    currentTable,
    })
}