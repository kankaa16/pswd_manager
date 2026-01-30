package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
)

// notw: lowercase==private in GO, encoding/json cant access them
type pswd struct {
	Id    int    `json:"id"`
	App   string `json:"app"`
	Uname string `json:"uname"`
	Pswd  string `json:"pswd"`
}

var store = []pswd{} //this means a list that will store al pswd objects as pswd is a struct

var count_id = 1

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		// example of sample
		// "Basic YWRtaW46YWRtaW4xMjM="
		if auth == "" {
			//if header==missing, return
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("No header for auth found!"))
			return
		}
		//split the header by " ", ie: ["Basic","YWRtaW46YWRtaW4xMjM"]

		//if parts.len!=2, then format of header is wrong, return!!

		// parts[0]="Basic" == auth type
		// parts[1] = encoded data to base64(username:password)

		parts := strings.Split(auth, " ")
		if len(parts) != 2 {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Invalid auth format"))
			return
		}

		//decoding the base string,
		//eg: "YWRtaW46YWRtaW4xMjM=" → "admin:admin123"

		decoded_byte, err := base64.StdEncoding.DecodeString(parts[1])
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Incorrect base64 encoding"))
			return
		}

		//convert the byte arr to string!
		decoded_str := string(decoded_byte)

		//splitting uname and pswd from decoded_str , ie:
		// "admin:admin123" == ["admin", "admin123"]

		credentials := strings.Split(decoded_str, ":")

		if len(credentials) != 2 {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Invalid credentials entered!"))
			return
		}

		username := credentials[0]
		password := credentials[1]

		//taking custom hardcoded pswd and uname, coz m just learning this shi

		if username != "kanka" || password != "kanka16" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Invalid username or password!"))
			return
		}
		next(w, r)

	}
}

func add_password(w http.ResponseWriter, r *http.Request) {
	var p pswd //variable p of type struct
	//ie p={id:0, app:"", uname:"",pswd:""}--empty obj created

	//think of newdecoder==json reader machine, does not read yet,
	//but .Decode(&p)=>actually reads the data and converts it into the pswd struct,
	//ie: read the json and put it into this variable
	json.NewDecoder(r.Body).Decode(&p)

	p.Id = count_id
	count_id++

	// append(slice==list, element) ie: take the slice store, add p to it, and return the new slice
	//eg: append(apple), but where?
	//hence, append(fridge,apple)
	store = append(store, p)

	//think of newencoder==json writer machine, does not write yet,
	//but .Encode(&p)=>actually writes the data and converts it into the pswd struct which can be sent to client,
	//ie: write the json and put it into this variable
	json.NewEncoder(w).Encode(p)
}

func show_list(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(store)
}

func main() {

	http.HandleFunc("/add", auth(add_password))
	http.HandleFunc("/list", auth(show_list))
	println("Server running on http://localhost:8080")
	http.ListenAndServe("localhost:8080", nil)

}
