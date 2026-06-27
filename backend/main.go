package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"github.com/rs/cors"
)

// =============================================================================
// Modelo
// =============================================================================

// Todo representa uma tarefa no sistema.
type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
}

// =============================================================================
// Variáveis globais (mantidas simples de propósito)
// =============================================================================

var (
	db  *sql.DB
	rdb *redis.Client
	ctx = context.Background()
)

// Chave usada no Redis para cachear a lista de tarefas.
const todoCacheKey = "todos:all"

// =============================================================================
// Main
// =============================================================================

func main() {
	// Configurações via variáveis de ambiente (padrão para containers)
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "tododb")

	redisHost := getEnv("REDIS_HOST", "localhost")
	redisPort := getEnv("REDIS_PORT", "6379")

	serverPort := getEnv("SERVER_PORT", "8080")

	// --- Conexão com PostgreSQL ---
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName,
	)

	var err error
	// Tenta conectar ao banco com retry (o banco pode demorar para subir)
	for i := 0; i < 30; i++ {
		db, err = sql.Open("postgres", dsn)
		if err == nil {
			err = db.Ping()
			if err == nil {
				break
			}
		}
		log.Printf("Aguardando PostgreSQL... tentativa %d/30", i+1)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("Falha ao conectar ao PostgreSQL: %v", err)
	}
	log.Println("✅ Conectado ao PostgreSQL")

	// Cria a tabela se não existir
	createTable()

	// --- Conexão com Redis ---
	rdb = redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", redisHost, redisPort),
	})

	// Testa conexão com Redis com retry
	for i := 0; i < 30; i++ {
		_, err = rdb.Ping(ctx).Result()
		if err == nil {
			break
		}
		log.Printf("Aguardando Redis... tentativa %d/30", i+1)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("Falha ao conectar ao Redis: %v", err)
	}
	log.Println("✅ Conectado ao Redis")

	// --- Rotas ---
	r := mux.NewRouter()

	// Rota de health check (usada pelo Kubernetes)
	r.HandleFunc("/healthz", healthHandler).Methods("GET")
	r.HandleFunc("/readyz", readyHandler).Methods("GET")

	// Rotas da API
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/todos", listTodos).Methods("GET")
	api.HandleFunc("/todos", createTodo).Methods("POST")
	api.HandleFunc("/todos/{id}", updateTodo).Methods("PUT")
	api.HandleFunc("/todos/{id}", deleteTodo).Methods("DELETE")

	// CORS para permitir chamadas do frontend
	handler := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type"},
		AllowCredentials: true,
	}).Handler(r)

	log.Printf("🚀 Servidor rodando na porta %s", serverPort)
	log.Fatal(http.ListenAndServe(":"+serverPort, handler))
}

// =============================================================================
// Banco de Dados
// =============================================================================

func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS todos (
		id SERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		completed BOOLEAN DEFAULT false,
		created_at TIMESTAMP DEFAULT NOW()
	);`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatalf("Erro ao criar tabela: %v", err)
	}
	log.Println("✅ Tabela 'todos' pronta")
}

// =============================================================================
// Handlers
// =============================================================================

// healthHandler — Liveness probe: se responde, o processo está vivo.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "alive"})
}

// readyHandler — Readiness probe: só retorna OK se DB e Redis estiverem acessíveis.
func readyHandler(w http.ResponseWriter, r *http.Request) {
	if err := db.Ping(); err != nil {
		http.Error(w, "database not ready", http.StatusServiceUnavailable)
		return
	}
	if _, err := rdb.Ping(ctx).Result(); err != nil {
		http.Error(w, "redis not ready", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
}

// listTodos — GET /api/todos
// Primeiro tenta buscar do cache Redis; se não houver, busca do PostgreSQL.
func listTodos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Tenta buscar do cache
	cached, err := rdb.Get(ctx, todoCacheKey).Result()
	if err == nil {
		log.Println("📦 Cache HIT — retornando do Redis")
		w.Header().Set("X-Cache-Status", "hit")
		w.Write([]byte(cached))
		return
	}

	log.Println("🔍 Cache MISS — buscando do PostgreSQL")

	rows, err := db.Query("SELECT id, title, completed, created_at FROM todos ORDER BY created_at DESC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	todos := []Todo{}
	for rows.Next() {
		var t Todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		todos = append(todos, t)
	}

	// Serializa e salva no cache por 30 segundos
	data, _ := json.Marshal(todos)
	rdb.Set(ctx, todoCacheKey, string(data), 30*time.Second)

	w.Write(data)
}

// createTodo — POST /api/todos
func createTodo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var t Todo
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	err := db.QueryRow(
		"INSERT INTO todos (title) VALUES ($1) RETURNING id, title, completed, created_at",
		t.Title,
	).Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Invalida o cache
	rdb.Del(ctx, todoCacheKey)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(t)
}

// updateTodo — PUT /api/todos/{id}
func updateTodo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := mux.Vars(r)["id"]

	var t Todo
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	err := db.QueryRow(
		"UPDATE todos SET completed = $1 WHERE id = $2 RETURNING id, title, completed, created_at",
		t.Completed, id,
	).Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt)
	if err != nil {
		http.Error(w, "Tarefa não encontrada", http.StatusNotFound)
		return
	}

	// Invalida o cache
	rdb.Del(ctx, todoCacheKey)

	json.NewEncoder(w).Encode(t)
}

// deleteTodo — DELETE /api/todos/{id}
func deleteTodo(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	result, err := db.Exec("DELETE FROM todos WHERE id = $1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Tarefa não encontrada", http.StatusNotFound)
		return
	}

	// Invalida o cache
	rdb.Del(ctx, todoCacheKey)

	w.WriteHeader(http.StatusNoContent)
}

// =============================================================================
// Helpers
// =============================================================================

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
