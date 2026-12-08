package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/graphql-go/graphql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Person struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"not null"`
	Phone     string    `json:"phone" gorm:"not null"`
	Address   string    `json:"address"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

func newGraphQLHandler(db *gorm.DB) (http.Handler, error) {
	personType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Person",
		Fields: graphql.Fields{
			"id":      &graphql.Field{Type: graphql.Int},
			"name":    &graphql.Field{Type: graphql.String},
			"phone":   &graphql.Field{Type: graphql.String},
			"address": &graphql.Field{Type: graphql.String},
			"email":   &graphql.Field{Type: graphql.String},
			"createdAt": &graphql.Field{
				Type: graphql.String,
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					var createdAt time.Time
					switch person := p.Source.(type) {
					case Person:
						createdAt = person.CreatedAt
					case *Person:
						createdAt = person.CreatedAt
					default:
						return nil, errors.New("could not read person timestamp")
					}
					return createdAt.UTC().Format(time.RFC3339), nil
				},
			},
		},
	})

	queryType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"hello": &graphql.Field{
				Type: graphql.String,
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					return "Hello from Go!", nil
				},
			},
			"people": &graphql.Field{
				Type: graphql.NewList(personType),
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					var people []Person
					if err := db.Order("id ASC").Find(&people).Error; err != nil {
						return nil, fmt.Errorf("read people: %w", err)
					}
					return people, nil
				},
			},
		},
	})

	mutationType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Mutation",
		Fields: graphql.Fields{
			"createPerson": &graphql.Field{
				Type: personType,
				Args: graphql.FieldConfigArgument{
					"name":    &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
					"phone":   &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
					"address": &graphql.ArgumentConfig{Type: graphql.String},
					"email":   &graphql.ArgumentConfig{Type: graphql.String},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					name, _ := p.Args["name"].(string)
					phone, _ := p.Args["phone"].(string)
					address, _ := p.Args["address"].(string)
					email, _ := p.Args["email"].(string)
					name = strings.TrimSpace(name)
					phone = strings.TrimSpace(phone)
					if name == "" {
						return nil, errors.New("name is required")
					}
					if phone == "" {
						return nil, errors.New("phone is required")
					}

					person := Person{
						Name:    name,
						Phone:   phone,
						Address: strings.TrimSpace(address),
						Email:   strings.TrimSpace(email),
					}
					if err := db.Create(&person).Error; err != nil {
						return nil, fmt.Errorf("save person: %w", err)
					}
					return &person, nil
				},
			},
			"deletePerson": &graphql.Field{
				Type: graphql.Boolean,
				Args: graphql.FieldConfigArgument{
					"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					id, ok := p.Args["id"].(int)
					if !ok || id < 1 {
						return nil, errors.New("id must be a positive integer")
					}

					result := db.Delete(&Person{}, id)
					if result.Error != nil {
						return nil, fmt.Errorf("delete person: %w", result.Error)
					}
					return result.RowsAffected > 0, nil
				},
			},
		},
	})

	schema, err := graphql.NewSchema(graphql.SchemaConfig{
		Query:    queryType,
		Mutation: mutationType,
	})
	if err != nil {
		return nil, fmt.Errorf("create GraphQL schema: %w", err)
	}

	return cors(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			Query     string                 `json:"query"`
			Variables map[string]interface{} `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request: invalid JSON", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(req.Query) == "" {
			http.Error(w, "bad request: query is required", http.StatusBadRequest)
			return
		}

		result := graphql.Do(graphql.Params{
			Schema:         schema,
			RequestString:  req.Query,
			VariableValues: req.Variables,
		})
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(result); err != nil {
			log.Printf("write GraphQL response: %v", err)
		}
	})), nil
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if strings.HasPrefix(origin, "http://localhost:") || strings.HasPrefix(origin, "http://127.0.0.1:") {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		log.Fatal("DATABASE_URL is required; see the project README for PostgreSQL setup")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect to PostgreSQL: %v", err)
	}
	if err := db.AutoMigrate(&Person{}); err != nil {
		log.Fatalf("migrate PostgreSQL schema: %v", err)
	}

	handler, err := newGraphQLHandler(db)
	if err != nil {
		log.Fatal(err)
	}

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8090"
	}
	address := ":" + strings.TrimPrefix(port, ":")
	log.Printf("GraphQL server on http://localhost:%s/graphql", strings.TrimPrefix(address, ":"))
	log.Fatal(http.ListenAndServe(address, handler))
}
