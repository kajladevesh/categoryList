package usecase

import (
	"bytes"
	"categorylist/src/internal/adaptors/persistance"
	"categorylist/src/internal/core/errors"
	"categorylist/src/internal/core/session"
	"categorylist/src/internal/core/user"
	"encoding/json"
	"fmt"
	"net/http"
)

type UserService struct {
	userRepo   persistance.UserRepo
	httpClient *http.Client
}

type Logdata struct {
	Username      string `json:"username"`
	Password      string `json:"password"`
	ExpiresInMins int    `json:"expireInMins"`
}

func GetUser(username string, password string) (*http.Response, error) {

	url := "https://dummyjson.com/auth/login"

	// Prepare the JSON body
	requestBody := map[string]interface{}{
		"username":      username,
		"password":      password,
		"expiresInMins": 30,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		panic(err)
	}

	// Send POST request
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	return resp, nil
}

//------------------------------------------------------------------------------------------------------

func NewUserService(userRepo persistance.UserRepo, baseUrl string) user.Service {
	return &UserService{
		userRepo:   userRepo,
		httpClient: http.DefaultClient,
	}
}

func (u *UserService) ValidateLoginRequest(requestData user.User) error {
	if requestData.Username == "" {
		return errors.ErrInvalidUsername
	}
	if requestData.Password == "" {
		return errors.ErrInvalidPassword
	}
	return nil
}

func (u *UserService) LoginUser(requestData user.User) (session.LoginResponse, error) {

	if err := u.ValidateLoginRequest(requestData); err != nil {
		switch err {
		case errors.ErrInvalidUsername:
			return session.LoginResponse{}, errors.ErrInvalidUsername
		case errors.ErrInvalidPassword:
			return session.LoginResponse{}, errors.ErrInvalidPassword
		default:
			return session.LoginResponse{}, errors.ErrInternalServer
		}
	}

	resp, err := GetUser(requestData.Username, requestData.Password)
	if err != nil {
		return session.LoginResponse{}, errors.ErrInternalServer
	}

	defer resp.Body.Close()

	var loginResp session.LoginResponse
	err = json.NewDecoder(resp.Body).Decode(&loginResp)
	if err != nil {
		return session.LoginResponse{}, errors.ErrInternalServer
	}

	err = u.userRepo.StoreUser(loginResp)
	if err != nil {
		// Handle "user already exists" error separately
		// returns the error message as a string.
		if err.Error() == "user with this email or username already exists" {
			return session.LoginResponse{}, errors.ErrUserAlreadyExists
		}

		fmt.Printf("error storing user: %v\n", err)
		return session.LoginResponse{}, errors.ErrInternalServer
	}
	return loginResp, nil

}

func (u *UserService) GetUserByToken(token string) (session.AuthResponse, error) {
	url := "https://dummyjson.com/auth/me"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return session.AuthResponse{}, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := u.httpClient.Do(req) // calling after initializing httpClient here
	if err != nil {
		return session.AuthResponse{}, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	var userResp session.AuthResponse
	err = json.NewDecoder(resp.Body).Decode(&userResp)
	if err != nil {
		return session.AuthResponse{}, fmt.Errorf("failed to decode response body: %w", err)
	}

	return userResp, nil
}
