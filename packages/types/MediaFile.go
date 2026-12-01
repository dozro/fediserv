package types

type MediaFile interface {
	GetStaticUrl() string
	IsLocal() bool
	NeedsToBeProxied() bool
}
