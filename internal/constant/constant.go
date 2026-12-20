package constant

const (
	AccessKeyId  = "access"
	RefreshKeyId = "refresh"

	AuthenticatedUserId = "authenticatedUserId"

	WishListVisibilityPublic      = "public"
	WishListVisibilityFriendsOnly = "friends_only"
	WishListVisibilityPrivate     = "private"

	ItemStatusAvailable = "available"
	ItemStatusReserved  = "reserved"
	ItemStatusReceived  = "received"

	MaxImageSize         = 5 << 20                  // 5 MiB
	MaxImageSizeBuffered = MaxImageSize + (1 << 20) // Adds 1 MiB size buffer
)
