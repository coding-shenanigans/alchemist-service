package handler

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"

	"github.com/coding-shenanigans/alchemist-service/internal/blobstore"
	"github.com/coding-shenanigans/alchemist-service/internal/database"
	"github.com/coding-shenanigans/alchemist-service/internal/repository"
	"github.com/coding-shenanigans/alchemist-service/internal/service"
)

// Registers all the endpoints handled by the service.
func RegisterEndpoints(
	public *gin.RouterGroup, protected *gin.RouterGroup, hybrid *gin.RouterGroup,
) {
	// connect to database
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("failed to connect to the database: %v", err)
	}

	transactor := repository.NewTransactor(db)

	// connect to blob storage
	gcs, err := blobstore.NewCloudStorage(context.Background())
	if err != nil {
		log.Fatalf("failed to connect to the blob storage: %v", err)
	}

	// create repositories
	userRepository := repository.NewUserRepository(db)
	sessionRepository := repository.NewSessionRepository(db)
	wishListRepository := repository.NewWishListRepository(db)
	itemRepository := repository.NewItemRepository(db)
	profileRepository := repository.NewProfileRepository(db)

	// create services
	authService := service.NewAuthService(
		transactor, userRepository, sessionRepository, profileRepository,
	)
	wishListService := service.NewWishListService(userRepository, wishListRepository)
	userService := service.NewUserService(userRepository, profileRepository, gcs)
	itemService := service.NewItemService(
		userRepository, wishListRepository, itemRepository,
	)

	// create handlers
	opsHandler := newOpsHandler()
	authHandler := newAuthHandler(authService)
	wishListHandler := newWishListHandler(wishListService)
	userHandler := newUserHandler(userService)
	itemHandler := newItemHandler(itemService)

	// register endpoints
	public.GET("/health", opsHandler.health)

	public.POST("/auth/signup", authHandler.signup)
	public.POST("/auth/signin", authHandler.signin)
	public.POST("/auth/refresh", authHandler.refresh)
	protected.POST("/auth/signout", authHandler.signout)

	hybrid.GET("/users/:username/profile", userHandler.getUserProfile)
	public.GET("/users", userHandler.listUsers)
	protected.PUT("/users/:username/profile/avatar", userHandler.uploadAvatar)
	protected.DELETE("/users/:username/profile/avatar", userHandler.deleteAvatar)

	protected.POST("/users/:username/wish-lists", wishListHandler.createWishList)
	hybrid.GET("/users/:username/wish-lists", wishListHandler.listWishLists)
	hybrid.GET("/users/:username/wish-lists/:wishListId", wishListHandler.getWishList)
	protected.PATCH("/users/:username/wish-lists/:wishListId", wishListHandler.updateWishList)
	protected.DELETE("/users/:username/wish-lists/:wishListId", wishListHandler.deleteWishList)

	protected.POST("/users/:username/wish-lists/:wishListId/items", itemHandler.createItem)
	hybrid.GET("/users/:username/wish-lists/:wishListId/items", itemHandler.listItems)
	hybrid.GET("/users/:username/wish-lists/:wishListId/items/:itemId", itemHandler.getItem)
	protected.PATCH("/users/:username/wish-lists/:wishListId/items/:itemId", itemHandler.updateItem)
	protected.DELETE("/users/:username/wish-lists/:wishListId/items/:itemId", itemHandler.deleteItem)
	protected.POST(
		"/users/:username/wish-lists/:wishListId/items/:itemId/reservation",
		itemHandler.reserveItem,
	)
	protected.DELETE(
		"/users/:username/wish-lists/:wishListId/items/:itemId/reservation",
		itemHandler.cancelItemReservation,
	)
}
