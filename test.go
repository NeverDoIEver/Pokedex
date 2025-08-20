package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

type HTTPRequestBody struct {
	Reviewers ReviewersArray `json:"reviewers,omitempty"`
}

type ReviewersArray struct {
	Rs []struct {
		Users User
	}
}

type User struct {
	User Name `json:"user`
}

type Name struct {
	Name string `json:"name`
}

func addReviewers(reviewers string) *ReviewersArray {
	reviewersSplit := strings.Split(reviewers, ",")
	rArray := &ReviewersArray{}
	for _, r := range reviewersSplit {
		u := &User{User: Name{Name: r}}
		// Error: cannot use u (variable of type *User) as struct{Users User} value in argument to append
		rArray.Rs = append(rArray.Rs, u)

		// rArray = append(rArray, u)
		// rArray{Rs: append(rArray.Rs, u)},
		// rArray{Rs: append(rArray, u)},
	}
	return rArray
}

func main() {
	testReviewers := "joan,john"

	prReviewers := addReviewers(testReviewers)
	requestBody := &HTTPRequestBody{
		// Error: cannot use prReviewers (variable of type *ReviewersArray) as ReviewersArray value in struct literal
		Reviewers: prReviewers,
	}

	jsonData, _ := json.MarshalIndent(requestBody, "", "  ")
	fmt.Println(string(jsonData))
}
