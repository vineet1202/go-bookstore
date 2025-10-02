package controllers

import (
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/vineet1202/go-bookstore/pkg/models"
	"github.com/vineet1202/go-bookstore/pkg/utils"
)

var NewBook models.Book

func GetBook(w http.ResponseWriter, r *http.Request) {
	newBooks := models.GetAllBooks()
	utils.WriteJSON(w, http.StatusOK, newBooks)
}

func GetBookById(w http.ResponseWriter, r *http.Request){
	vars := mux.Vars(r)
	id := vars["bookId"]
	if id == "" {
		utils.WriteJSON(w, http.StatusBadRequest, "Id is required")
		return
	}
	ID, err := strconv.Atoi(id)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
    	return
	}
	bookDetails, result := models.GetBookById(int64(ID))
	if result.Error != nil {
		utils.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "book not found"})
		return
	}
	utils.WriteJSON(w, http.StatusOK, bookDetails) 
}

func CreateBook(w http.ResponseWriter, r *http.Request){
	newBook := &models.Book{}
	utils.ParseBody(r, newBook)
	b := newBook.CreateBook()
	utils.WriteJSON(w, http.StatusOK, b)
}

func DeleteBook(w http.ResponseWriter, r *http.Request){
	vars := mux.Vars(r)
	id := vars["bookId"]
	if id == "" {
		utils.WriteJSON(w, http.StatusBadRequest, "Id is required")
		return
	}
	ID, err := strconv.Atoi(id)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
    	return
	}
	models.DeleteBook(int64(ID))
	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "book deleted successfully"})
}

func UpdateBook(w http.ResponseWriter, r *http.Request){
	var updatedBook = &models.Book{}
	utils.ParseBody(r, updatedBook)
	vars := mux.Vars(r)
	id := vars["bookId"]
	if id == "" {
		utils.WriteJSON(w, http.StatusBadRequest, "Id is required")
		return
	}
	ID, err := strconv.Atoi(id)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
    	return
	}
	//check if book exists already
	bookDetails, db := models.GetBookById(int64(ID))
	if db.Error != nil {
    	utils.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "book not found"})
    	return
	}
	if updatedBook.Name != ""{
		bookDetails.Name = updatedBook.Name
	}
	if updatedBook.Author != ""{
		bookDetails.Author = updatedBook.Author
	}
	if updatedBook.Publication != ""{
		bookDetails.Publication = updatedBook.Publication
	}
	db.Save(&bookDetails)
	utils.WriteJSON(w, http.StatusOK, bookDetails)
}