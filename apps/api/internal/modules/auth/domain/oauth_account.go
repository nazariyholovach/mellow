package domain

import "errors"

var ErrOAuthAccountNotFound = errors.New("oauth account not found")

type OAuthProviderName string

const OAuthProviderGoogle OAuthProviderName = "google"
