package controllers

import (
	"fmt"
	"time"

	"net/http"


	"goMod/dto"
	"goMod/service"
	"goMod/utils/helper"
)

type UserController struct {
    UserService service.UserService
}

func NewUserController(
    userService service.UserService,
) *UserController {
    return &UserController{
        UserService: userService,
    }
}

func (u *UserController) CreateUser(
    w http.ResponseWriter,
    r *http.Request,
) {
    value := r.Context().Value(dto.UserCreateKey)
    user, ok := value.(*dto.CreateUserRequestDTO)

    if !ok || user == nil {
        helper.WriteJsonErrResponse(w, http.StatusBadRequest,"Invalid user request",nil)
        return
    }

    created, err := u.UserService.CreateUser(
        user.Username,
        user.Email,
        user.Password,
    )

    if err != nil {
        if err == service.ErrUserAlreadyExists {
            helper.WriteJsonErrResponse(
                w,
                http.StatusConflict,
                "Email or username already exists",
                err,
            )
            return
        }

        helper.WriteJsonErrResponse(
            w,
            http.StatusInternalServerError,
            "Failed to create user",
            err,
        )
        return
    }

    helper.WriteJsonSucResp(
        w,
        http.StatusCreated,
        "User created successfully",
        created,
    )
}

func (u *UserController) LoginUser(
    w http.ResponseWriter,
    r *http.Request,
) {
    value := r.Context().Value(dto.PayloadKey)
    payload, ok := value.(*dto.LoginUserRequestDTO)
    if !ok || payload == nil {
        helper.WriteJsonErrResponse(
            w,
            http.StatusBadRequest,
            "Invalid login request",
            nil,
        )
        return
    }

    token, err := u.UserService.LoginUser(payload)
    if err != nil {
        helper.WriteJsonErrResponse(
            w,
            http.StatusUnauthorized,
            "Invalid email or password",
            err,
        )
        return
    }
    // store token in cookie 
    cookie := &http.Cookie{
        Name: "auth_Token",
        Value: token,
        Path: "/",
        Expires: time.Now().Add(24*time.Hour),
        HttpOnly: true,
        Secure: true,
        SameSite: http.SameSiteStrictMode,
    }
    http.SetCookie(w,cookie);
    helper.WriteJsonSucResp(
        w,
        http.StatusOK,
        "Login successful",
        map[string]string{
            "token": token,
        },
    )
}

func (u *UserController) GetUser(
    w http.ResponseWriter,
    r *http.Request,
) {

   fmt.Println("Fetching user by ID in UserController")
	// extract userid from url parameters
	userId := r.URL.Query().Get("id")
	if userId == "" {
		userId = r.Context().Value("userID").(string) // Fallback to context if not in URL
	}

	fmt.Println("User ID from context or query:", userId)

	if userId == "" {
		helper.WriteJsonErrResponse(w, http.StatusBadRequest, "User ID is required", fmt.Errorf("missing user ID"))
		return
	}
	user, err := u.UserService.GetUser(userId)
	if err != nil {
		helper.WriteJsonErrResponse(w, http.StatusInternalServerError, "Failed to fetch user", err)
		return
	}
	if user == nil {
		helper.WriteJsonErrResponse(w, http.StatusNotFound, "User not found", fmt.Errorf("user with ID  not found", userId))
		return
	}
	helper.WriteJsonSucResp(w, http.StatusOK, "User fetched successfully", user)
	fmt.Println("User fetched successfully:", user)
}
