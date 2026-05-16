package provider

import "errors"

var (
	ErrProviderNotFound   = errors.New("provider not found")
	ErrInvalidCredentials = errors.New("invalid provider credentials")
	ErrRateLimited        = errors.New("provider rate limit exceeded")
	ErrSyncFailed         = errors.New("sync failed")
	ErrUserNotFound       = errors.New("user not found")
	ErrLicenseNotFound    = errors.New("license not found")
)
