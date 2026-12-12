package middleware

import (
	"context"
	"net/http"

	"goMod/dto"
    
	"goMod/utils/helper"
)



func LoginMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            next.ServeHTTP(w, r)
            return
        }

        var payload dto.LoginUserRequestDTO

        if err := helper.ReadJsonBody(r, &payload); err != nil {
            helper.WriteJsonErrResponse(
                w,
                http.StatusBadRequest,
                "Invalid request body",
                err,
            )
            return
        }

        if err := helper.ValidateStruct(payload); err != nil {
            helper.WriteJsonErrResponse(
                w,
                http.StatusBadRequest,
                "Validation failed",
                err,
            )
            return
        }

        ctx := context.WithValue(
            r.Context(),
            dto.PayloadKey,
            &payload,
        )

        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

func CreateUserMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            next.ServeHTTP(w, r)
            return
        }

        var payload dto.CreateUserRequestDTO

        if err := helper.ReadJsonBody(r, &payload); err != nil {
            helper.WriteJsonErrResponse(
                w,
                http.StatusBadRequest,
                "Invalid request body",
                err,
            )
            return
        }

        if err := helper.ValidateStruct(payload); err != nil {
            helper.WriteJsonErrResponse(
                w,
                http.StatusBadRequest,
                "Validation failed",
                err,
            )
            return
        }

        ctx := context.WithValue(
            r.Context(),
            dto.UserCreateKey,
            &payload,
        )

        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
func UserCreateRequestValidator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload dto.CreateUserRequestDTO

		// Read and decode the JSON body into the payload
		if err := helper.ReadJsonBody(r, &payload); err != nil {
			helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid request body", err)
			return
		}

		// Validate the payload using the helper.ValidateStructce
		if err := helper.ValidateStruct(payload); err != nil {
			helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Validation failed", err)
			return
		}

		ctx := context.WithValue(r.Context(), "payload", payload)

		next.ServeHTTP(w, r.WithContext(ctx)) // Call the next handler in the chain
	})
}

func CreateRoleRequestValidator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload dto.CreateRoleRequestDTO

		// Read and decode the JSON body into the payload
		if err := helper.ReadJsonBody(r, &payload); err != nil {
			helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid request body", err)
			return
		}

		// Validate the payload using the helper.ValidateStructce
		if err := helper.ValidateStruct(payload); err != nil {
			helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Validation failed", err)
			return
		}

		ctx := context.WithValue(r.Context(), "payload", payload)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func UpdateRoleRequestValidator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload dto.UpdateRoleRequestDTO

		// Read and decode the JSON body into the payload
		if err := helper.ReadJsonBody(r, &payload); err != nil {
			helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid request body", err)
			return
		}

		// Validate the payload using the helper.ValidateStructce
		if err := helper.ValidateStruct(payload); err != nil {
			helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Validation failed", err)
			return
		}

		ctx := context.WithValue(r.Context(), "payload", payload)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func AssignPermissionRequestValidator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload dto.AssignPermissionRequestDTO

		// Read and decode the JSON body into the payload
		if err := helper.ReadJsonBody(r, &payload); err != nil {
			helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid request body", err)
			return
		}

		// Validate the payload using the helper.ValidateStructce
		if err := helper.ValidateStruct(payload); err != nil {
			helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Validation failed", err)
			return
		}

		ctx := context.WithValue(r.Context(), "payload", payload)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RemovePermissionRequestValidator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload dto.RemovePermissionRequestDTO

		// Read and decode the JSON body into the payload
		if err := helper.ReadJsonBody(r, &payload); err != nil {
			helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Invalid request body", err)
			return
		}

		// Validate the payload using the helper.ValidateStructce
		if err := helper.ValidateStruct(payload); err != nil {
			helper.WriteJsonErrResponse(w, http.StatusBadRequest, "Validation failed", err)
			return
		}

		ctx := context.WithValue(r.Context(), "payload", payload)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}