package graphql

import (
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"go.uber.org/zap"

	"github.com/user-service/internal/domain/service"
	"github.com/user-service/internal/infrastructure/auth"
)

// Server represents the GraphQL server
type Server struct {
	userService service.UserService
	authService *auth.JWTService
	logger      *zap.Logger
}

// NewServer creates a new GraphQL server
func NewServer(
	userService service.UserService,
	authService *auth.JWTService,
	logger *zap.Logger,
) *Server {
	return &Server{
		userService: userService,
		authService: authService,
		logger:      logger,
	}
}

// Handler returns the GraphQL handler
func (s *Server) Handler() http.Handler {
	// Create resolver
	resolver := &Resolver{
		userService: s.userService,
		authService: s.authService,
		logger:      s.logger,
	}

	// Create config
	config := Config{
		Resolvers: resolver,
	}

	// Create handler
	h := handler.NewDefaultServer(NewExecutableSchema(config))

	// Add middleware
	return s.addMiddleware(h)
}

// PlaygroundHandler returns the GraphQL playground handler
func (s *Server) PlaygroundHandler() http.Handler {
	return playground.Handler("GraphQL Playground", "/graphql")
}

// addMiddleware adds middleware to the GraphQL handler
func (s *Server) addMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract token from Authorization header
		token := r.Header.Get("Authorization")
		if token != "" {
			// Remove "Bearer " prefix
			if len(token) > 7 && token[:7] == "Bearer " {
				token = token[7:]
			}

			// Validate token
			claims, err := s.authService.ValidateToken(token)
			if err == nil {
				// Add claims to context
				ctx := r.Context()
				ctx = context.WithValue(ctx, "user_id", claims.UserID)
				ctx = context.WithValue(ctx, "username", claims.Username)
				ctx = context.WithValue(ctx, "email", claims.Email)
				ctx = context.WithValue(ctx, "role", claims.Role)
				r = r.WithContext(ctx)
			}
		}

		next.ServeHTTP(w, r)
	})
}