package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"project/db"
	"project/models"
	"project/utils"
)

func DeleteTodo(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	path := strings.TrimPrefix(r.URL.Path, "/api/todos/")
	id, err := strconv.ParseUint(path, 10, 32)
	if err != nil {
		utils.SendError(w, "Invalid todo ID", http.StatusBadRequest)
		return
	}

	var todo models.Todo
	if err := db.DB.First(&todo, id).Error; err != nil {
		if err.Error() == "record not found" {
			utils.SendError(w, "Todo not found", http.StatusNotFound)
			return
		}
		utils.SendError(w, "Failed to fetch todo", http.StatusInternalServerError)
		return
	}

	if err := db.DB.Delete(&todo).Error; err != nil {
		utils.SendError(w, "Failed to delete todo", http.StatusInternalServerError)
		return
	}

	utils.SendSuccess(w, map[string]interface{}{
		"message": "Todo deleted successfully",
		"id":      id,
	})
}
