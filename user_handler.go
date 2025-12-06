package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

var userService = NewUserService()

func CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	savedUser := userService.Create(user)

	go LogUserAction("CREATE", savedUser.ID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(savedUser)

}

func GetAllUsersHandler(w http.ResponseWriter, r *http.Request) {
	users := userService.GetAll()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func GetUserByIDHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])
	user, ok := userService.GetByID(id)
	if !ok {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	updatedUser, ok := userService.Update(id, user)
	if !ok {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	go LogUserAction("UPDATE", updatedUser.ID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedUser)

}

func DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])
	ok := userService.Delete(id)
	if !ok {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	go LogUserAction("DELETE", id)

	w.WriteHeader(http.StatusNoContent)

}
