package echoapi

type dtoErrorResponse struct {
	Error string `json:"error"`
}

// __!!____DTOs_____!!__//
// __!!__HANDLERS__!!__//
// ------------------------------------------- //
type dtoTestWordRequest struct {
	Payload string `json:"payload"`
}
type dtoTestWordResponse struct {
	Valid bool `json:"valid"`
}

// ------------------------------------------- //
type dtoUserRegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// ------------------------------------------- //
type dtoUserVerificationCodeRequest struct {
	Code string `json:"code"`
}
