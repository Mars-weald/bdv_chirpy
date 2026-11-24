package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/Mars-weald/bdv_chirpy/internal/auth"
)

func (conf apiConfig) loginHandler(writer http.ResponseWriter, req *http.Request) {
	type loginCreds struct {
		Password string
		Email    string
	}
	//get credentials from request
	creds := loginCreds{}
	decoderPin := json.NewDecoder(req.Body)
	defer req.Body.Close()
	err := decoderPin.Decode(&creds)
	if err != nil {
		fmt.Printf("ERROR decoding: %s\n", err)
		os.Exit(1)
	}

	userToLogin, err := conf.qs.GetUserByEmail(req.Context(), creds.Email)
	if err != nil {
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(401)
		writer.Write([]byte("incorrect email or password"))
		return
	}

	hashbrown := strings.TrimSpace(userToLogin.HashedPassword)
	passwordCheck, err := auth.CheckPasswordHash(creds.Password, hashbrown)
	if err != nil {
		fmt.Printf("ERROR validating password: %s\n", err)
		return
	}

	if passwordCheck == false {
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(401)
		writer.Write([]byte("incorrect email or password"))
	} else {
		newUser := User{
			ID:        userToLogin.ID,
			CreatedAt: userToLogin.CreatedAt,
			UpdatedAt: userToLogin.UpdatedAt,
			Email:     userToLogin.Email,
		}
		resData, err := json.Marshal(newUser)
		if err != nil {
			fmt.Printf("ERROR marshaling json: %s\n", err)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(200)
		writer.Write(resData)
	}
}
