package main


import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

func home(w http.ResponseWriter, r *http.Request) {
	ts, err := template.ParseFiles("./ui/html/base.tmpl")
	if err != nil{
		log.Print(err.Error())
		http.Error(w,"internal error",http.StatusInternalServerError)
		return
	}
	err = ts.ExecuteTemplate(w, "base",nil)
	if err != nil{
		log.Print(err.Error())
		http.Error(w,"internal server error",http.StatusInternalServerError)
	}
}

func snippetView(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id < 1{
		http.NotFound(w,r)
		return
	}

	msg := fmt.Sprintf("Snippet con id especifico %d",id)
	w.Write([]byte(msg))

}

func snippetCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Display a form for creating a new snippet"))
}

func snippetCreatePost(w http.ResponseWriter, r *http.Request) {
	
	
	w.Header().Set("Content-Type","application/json")
	
	w.Header().Add("server","go")
	w.Header().Add("Cualquier","Cosa que va al header")
	
	w.WriteHeader(http.StatusCreated)

	w.Write([]byte("Creado el post"))

}

