 package main
 
import (
	"log"
	"net/http"
)

func main() {
	cfg:= config{
		addr:":8080",
		db:dbConfig{},
	}
	app:= &application{
		config: cfg,
	}
	handler:=app.mount()
	log.Println("server running on",app.config.addr)
	err:=http.ListenAndServe(app.config.addr,handler)
	if err!=nil{
		log.Fatal(err)
	}
}