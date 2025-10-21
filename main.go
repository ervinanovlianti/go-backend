package main

import (
    "database/sql"
    "encoding/json"
    "fmt"
    "log"
    "net/http"

    _ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

func initDB() {
    var err error
    dsn := "root:toor@tcp(localhost:3308)/example"

    db, err = sql.Open("mysql", dsn)
    if err != nil {
        log.Fatal(err)
    }

    err = db.Ping()
    if err != nil {
        log.Fatal("Cannot connect to database:", err)
    }

    fmt.Println("Database connected successfully!")
}

func getUsersFromDB(w http.ResponseWriter, r *http.Request) {
    rows, err := db.Query("SELECT id, name, email FROM users")
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    var users []User
    for rows.Next() {
        var user User
        err := rows.Scan(&user.ID, &user.Name, &user.Email)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        users = append(users, user)
    }

    if len(users) == 0 {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusNotFound)
        json.NewEncoder(w).Encode(map[string]string{
            "message": "no data found",
        })
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(users)
}

func getUserByIdFromDB(w http.ResponseWriter, r *http.Request, id int) {
    var user User
    err := db.QueryRow("SELECT id, name, email FROM users WHERE id = ?", id).
        Scan(&user.ID, &user.Name, &user.Email)

    if err == sql.ErrNoRows {
        http.Error(w, "User not found", http.StatusNotFound)
        return
    }
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(user)
}

func createUserInDB(w http.ResponseWriter, r *http.Request) {
    var newUser User
    err := json.NewDecoder(r.Body).Decode(&newUser)
    if err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{
            "message": "invalid request body",
            "error":   err.Error(),
        })
        return
    }

    // Validasi input
    if newUser.Name == "" || newUser.Email == "" {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{
            "message": "name and email are required",
        })
        return
    }

    result, err := db.Exec("INSERT INTO users (name, email) VALUES (?, ?)",
        newUser.Name, newUser.Email)
    if err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusInternalServerError)
        json.NewEncoder(w).Encode(map[string]string{
            "message": "failed to create user",
            "error":   err.Error(),
        })
        return
    }

    id, _ := result.LastInsertId()
    newUser.ID = int(id)

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(map[string]interface{}{
        "message": "user created successfully",
        "data":    newUser,
    })
}

func updateUserInDB(w http.ResponseWriter, r *http.Request, id int) {
    var updatedUser User
    err := json.NewDecoder(r.Body).Decode(&updatedUser)
    if err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{
            "message": "invalid request body",
            "error":   err.Error(),
        })
        return
    }

    // Validasi input
    if updatedUser.Name == "" || updatedUser.Email == "" {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{
            "message": "name and email are required",
        })
        return
    }

    // Check if user exists
    var exists bool
    err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)", id).Scan(&exists)
    if err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusInternalServerError)
        json.NewEncoder(w).Encode(map[string]string{
            "message": "failed to check user",
            "error":   err.Error(),
        })
        return
    }

    if !exists {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusNotFound)
        json.NewEncoder(w).Encode(map[string]string{
            "message": "user not found",
        })
        return
    }

    // Update user
    _, err = db.Exec("UPDATE users SET name = ?, email = ? WHERE id = ?",
        updatedUser.Name, updatedUser.Email, id)
    if err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusInternalServerError)
        json.NewEncoder(w).Encode(map[string]string{
            "message": "failed to update user",
            "error":   err.Error(),
        })
        return
    }

    updatedUser.ID = id

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "message": "user updated successfully",
        "data":    updatedUser,
    })
}

func deleteUserFromDB(w http.ResponseWriter, r *http.Request, id int) {
    var exists bool
    err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)", id).Scan(&exists)
    if err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusInternalServerError)
        json.NewEncoder(w).Encode(map[string]string{
            "message": "failed to check user",
            "error":   err.Error(),
        })
        return
    }

    if !exists {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusNotFound)
        json.NewEncoder(w).Encode(map[string]string{
            "message": "user not found",
        })
        return
    }

    // Delete user
    _, err = db.Exec("DELETE FROM users WHERE id = ?", id)
    if err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusInternalServerError)
        json.NewEncoder(w).Encode(map[string]string{
            "message": "failed to delete user",
            "error":   err.Error(),
        })
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{
        "message": "user deleted successfully",
    })
}

func enableCORS(w http.ResponseWriter) {
    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func main() {
    initDB()
    defer db.Close()

    http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
        enableCORS(w)
        if r.Method == http.MethodGet {
            getUsersFromDB(w, r)
        } else if r.Method == http.MethodPost {
            createUserInDB(w, r)
        }
    })

    http.HandleFunc("/user/", func(w http.ResponseWriter, r *http.Request) {
        enableCORS(w)

        if r.Method == http.MethodOptions {
            return
        }

        var id int
        _, err := fmt.Sscanf(r.URL.Path, "/user/%d", &id)
        if err != nil {
            http.Error(w, "Invalid user ID", http.StatusBadRequest)
            return
        }

        if r.Method == http.MethodGet {
            getUserByIdFromDB(w, r, id)
        } else if r.Method == http.MethodPut {
            updateUserInDB(w, r, id)
        } else if r.Method == http.MethodDelete {
            deleteUserFromDB(w, r, id)
        } else {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        }
    })


    fmt.Println("Server running on http://localhost:8000")
    http.ListenAndServe(":8000", nil)
}
