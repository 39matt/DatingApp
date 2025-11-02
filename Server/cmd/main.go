package main

import (
	"Server/domain"
	"Server/repository"
	"Server/service"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type Server struct {
	driver          neo4j.DriverWithContext
	userService     *service.UserService
	interestService *service.InterestService
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbUri := os.Getenv("NEO_URI")
	dbUser := os.Getenv("NEO_USERNAME")
	dbPassword := os.Getenv("NEO_PASSWORD")

	driver, err := neo4j.NewDriverWithContext(dbUri, neo4j.BasicAuth(dbUser, dbPassword, ""))
	if err != nil {
		log.Fatalf("Failed to create Neo4j driver: %v", err)
	}
	defer driver.Close(ctx)

	userRepo := repository.NewUserRepository(driver)
	userService := service.NewUserService(userRepo)
	interestRepo := repository.NewInterestRepository(driver)
	interestService := service.NewInterestService(interestRepo)
	server := &Server{driver: driver, userService: userService, interestService: interestService}

	router := gin.Default()
	router.Use(corsMiddleware())
	router.POST("/register", server.registerHandler)
	router.POST("/login", server.loginHandler)
	router.POST("/get-profile", server.getProfileHandler)
	router.PATCH("/update-profile", server.updateProfileHandler)
	router.POST("/add-interest", server.addInterestHandler)
	router.GET("/get-all-interests", server.getAllInterestsHandler)
	router.POST("/add-user-interest", server.addUserInterestHandler)
	router.POST("/get-user-interests", server.getUserInterestsHandler)
	router.DELETE("/delete-interest", server.deleteInterestHandler)
	router.POST("/get-recommendations", server.getRecommendations)
	router.POST("/send-like", server.sendLike)
	router.POST("/send-pass", server.sendPass)
	router.POST("/get-matches", server.getMatches)

	err = driver.VerifyConnectivity(ctx)
	if err != nil {
		panic(err)
	}
	log.Fatal(router.Run(":8080"))
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, PATCH, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if c.Request.Method == http.MethodOptions {
			c.Writer.WriteHeader(http.StatusOK)
			return
		}

		c.Next()
	}
}

type AuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *Server) registerHandler(c *gin.Context) {
	var req AuthRequest
	err := json.NewDecoder(c.Request.Body).Decode(&req)
	if err != nil {
		http.Error(c.Writer, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	user, err := s.userService.CreateNewUser(domain.User{
		Username: req.Username,
		Password: req.Password,
		Name:     "",
		Surname:  "",
		Age:      18,
	}, ctx)
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusInternalServerError)
		return
	}

	c.Writer.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(c.Writer).Encode(map[string]string{"message": fmt.Sprintf("User %s registered successfully", user.Username)})
	if err != nil {
		http.Error(c.Writer, fmt.Sprintf("Failed to get user profile: %v", err), http.StatusInternalServerError)
		return
	}
}

func (s *Server) loginHandler(c *gin.Context) {
	var req AuthRequest
	err := json.NewDecoder(c.Request.Body).Decode(&req)
	if err != nil {
		http.Error(c.Writer, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	user, err := s.userService.Authorize(req.Username, req.Password, ctx)
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusInternalServerError)
	}
	if user == nil {
		http.Error(c.Writer, "Incorrect username or password.", http.StatusUnauthorized)
		return
	}

	c.Writer.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(c.Writer).Encode(
		map[string]domain.User{"profile": *user},
	)
	if err != nil {
		http.Error(c.Writer, fmt.Sprintf("Failed to get user profile: %v", err), http.StatusInternalServerError)
		return
	}
}

func (s *Server) getProfileHandler(c *gin.Context) {
	var req AuthRequest
	err := json.NewDecoder(c.Request.Body).Decode(&req)
	if err != nil {
		http.Error(c.Writer, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()
	user, err := s.userService.GetProfileData(req.Username, ctx)
	if err != nil {
		if err.Error() == "unauthorized" {
			http.Error(c.Writer, "Invalid credentials!", http.StatusUnauthorized)
			return
		}
		http.Error(c.Writer, fmt.Sprintf("No user named %s", req.Username), http.StatusInternalServerError)
		return
	}

	c.Writer.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(c.Writer).Encode(
		map[string]*domain.User{"profile": user},
	)
	if err != nil {
		http.Error(c.Writer, fmt.Sprintf("Failed to get user profile: %v", err), http.StatusInternalServerError)
	}
}

type UpdateProfileRequest struct {
	User      domain.User `json:"user"`
	Interests []string    `json:"interests"`
}

func (s *Server) updateProfileHandler(c *gin.Context) {
	var req UpdateProfileRequest
	err := json.NewDecoder(c.Request.Body).Decode(&req)
	if err != nil {
		http.Error(c.Writer, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	user, err := s.userService.UpdateProfile(req.User, ctx)
	if err != nil {
		http.Error(c.Writer, fmt.Sprintf("Error updating profile."), http.StatusInternalServerError)
		return
	}

	interests, err := s.userService.UpdateUserInterests(req.User.Username, req.Interests, ctx)
	if err != nil {
		http.Error(c.Writer, fmt.Sprintf("Error updating users interests."), http.StatusInternalServerError)
		return
	}

	c.Writer.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(c.Writer).Encode(
		map[string]any{"profile": user, "interests": interests},
	)
	if err != nil {
		http.Error(c.Writer, fmt.Sprintf("Failed to get user profile: %v", err), http.StatusInternalServerError)
	}
}

type UserAddInterestRequest struct {
	Username     string `json:"username"`
	InterestName string `json:"interest_name"`
}

func (s *Server) addUserInterestHandler(c *gin.Context) {
	var req UserAddInterestRequest
	err := json.NewDecoder(c.Request.Body).Decode(&req)
	if err != nil {
		http.Error(c.Writer, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	err = s.userService.AddUserInterest(req.Username, req.InterestName, ctx)
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusInternalServerError)
		return
	}

	c.Writer.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(c.Writer).Encode(map[string]string{"message": fmt.Sprintf("Interest %s successfully added to %s", req.InterestName, req.Username)})
	if err != nil {
		http.Error(c.Writer, fmt.Sprintf("Failed to add interest to user: %v", err), http.StatusInternalServerError)
		return
	}
}

type GetUserInterestsRequest struct {
	Username string `json:"username"`
}

func (s *Server) getUserInterestsHandler(c *gin.Context) {
	var req GetUserInterestsRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil {
		http.Error(c.Writer, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	interests, err := s.userService.GetUserInterests(req.Username, ctx)
	if err != nil {
		http.Error(c.Writer, fmt.Sprintf("Error getting interests: %v", err), http.StatusInternalServerError)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"username":  req.Username,
		"interests": interests,
	})
}

type AddInterestRequest struct {
	Interest domain.Interest `json:"interest"`
}

func (s *Server) addInterestHandler(c *gin.Context) {
	var req AddInterestRequest
	err := json.NewDecoder(c.Request.Body).Decode(&req)
	if err != nil {
		http.Error(c.Writer, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	interest, err := s.interestService.CreateNewInterest(domain.Interest{
		Name:  req.Interest.Name,
		Color: req.Interest.Color,
	}, ctx)
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusInternalServerError)
		return
	}

	c.Writer.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(c.Writer).Encode(map[string]string{"message": fmt.Sprintf("Interest %s added successfully", interest.Name)})
	if err != nil {
		http.Error(c.Writer, fmt.Sprintf("Failed to get interest: %v", err), http.StatusInternalServerError)
		return
	}
}

func (s *Server) getAllInterestsHandler(c *gin.Context) {

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	interests, err := s.interestService.GetAllInterests(ctx)
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusInternalServerError)
		return
	}

	c.Writer.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(c.Writer).Encode(map[string]any{"message": fmt.Sprintf("Successfully fetched all interests"), "interests": interests})
	if err != nil {
		http.Error(c.Writer, fmt.Sprintf("Failed to get interests: %v", err), http.StatusInternalServerError)
		return
	}
}

type DeleteInterestRequest struct {
	InterestName string `json:"interest"`
}

func (s *Server) deleteInterestHandler(c *gin.Context) {
	var req DeleteInterestRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil {
		http.Error(c.Writer, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	err := s.interestService.DeleteInterest(req.InterestName, ctx)
	if err != nil {
		http.Error(c.Writer, fmt.Sprintf("Failed to delete interest: %v", err), http.StatusInternalServerError)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("Interest '%s' deleted", req.InterestName)})
}

type GetRecommendationRequest struct {
	Username string `json:"username"`
	Limit    int    `json:"limit"`
}

func (s *Server) getRecommendations(c *gin.Context) {
	var req GetRecommendationRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil {
		http.Error(c.Writer, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	recommendations, err := s.userService.GetRecommendations(req.Username, req.Limit, ctx)
	if err != nil {
		http.Error(c.Writer, fmt.Sprintf("Failed to get recommendations: %v", err), http.StatusInternalServerError)
		return
	}

	c.Writer.Header().Set("Content-Type", "application/json")
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("Recommendations successfully retrieved for %s ", req.Username), "recommendations": recommendations})
}

type SendLikePassRequest struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func (s *Server) sendLike(c *gin.Context) {
	var req SendLikePassRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil {
		http.Error(c.Writer, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	err := s.userService.SendLike(req.From, req.To, ctx)
	if err != nil {
		http.Error(c.Writer, fmt.Sprintf("Failed to send like: %v", err), http.StatusInternalServerError)
		return
	}

	c.Writer.Header().Set("Content-Type", "application/json")
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("User %s successfully liked %s", req.From, req.To)})
}

func (s *Server) sendPass(c *gin.Context) {
	var req SendLikePassRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil {
		http.Error(c.Writer, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	err := s.userService.SendPass(req.From, req.To, ctx)
	if err != nil {
		http.Error(c.Writer, fmt.Sprintf("Failed to send pass: %v", err), http.StatusInternalServerError)
		return
	}

	c.Writer.Header().Set("Content-Type", "application/json")
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("User %s successfully passed %s", req.From, req.To)})
}

type GetMatchesRequest struct {
	Username string `json:"username"`
}

func (s *Server) getMatches(c *gin.Context) {
	var req GetMatchesRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil {
		http.Error(c.Writer, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	matches, err := s.userService.GetMatches(req.Username, ctx)
	if err != nil {
		http.Error(c.Writer, fmt.Sprintf("Error getting matches: %v", err), http.StatusInternalServerError)
		return
	}

	c.Writer.Header().Set("Content-Type", "application/json")
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("Matches successfully retrieved for %s ", req.Username), "matches": matches})
}
