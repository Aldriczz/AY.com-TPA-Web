package models

type GoogleOAuthRequest struct {
	TokenID    string `json:"tokenId"`
	AccessToken string `json:"accessToken"`
}

type GoogleSignupRequest struct {
	Email         string `json:"email"`
	Name          string `json:"name"`
	Username      string `json:"username"`
	ProfilePicURL string `json:"profilePicURL"`
	GoogleID      string `json:"googleId"`
}

type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
	Locale        string `json:"locale"`
}

type GoogleOAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}
