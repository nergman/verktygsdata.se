package tooldb

import (
    "database/sql"
    "encoding/json"
    "log"

    _ "github.com/mattn/go-sqlite3"
)

// Tool represents a generic tool with its properties stored as JSON.
type Tool struct {
    ID         int64
    Name       string
    Type       string // e.g., "milling", "turning"
    Properties map[string]interface{}
    Machines   []string
}

var db *sql.DB

// InitDB initializes the database connection and creates tables if they don't exist.
func InitDB(dataSourceName string) error {
    var err error
    db, err = sql.Open("sqlite3", dataSourceName)
    if err != nil {
        return err
    }

    if err = db.Ping(); err != nil {
        return err
    }

    // Create tables
    if err = createTables(); err != nil {
        return err
    }

    return nil
}

// createTables sets up the database schema.
func createTables() error {
    sqlStmt := `
    CREATE TABLE IF NOT EXISTS machines (
        id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL UNIQUE
    );
    CREATE TABLE IF NOT EXISTS tools (
        id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        type TEXT NOT NULL,
        properties TEXT -- JSON object
    );
    CREATE TABLE IF NOT EXISTS tool_machine_map (
        tool_id INTEGER,
        machine_id INTEGER,
        FOREIGN KEY(tool_id) REFERENCES tools(id),
        FOREIGN KEY(machine_id) REFERENCES machines(id),
        PRIMARY KEY (tool_id, machine_id)
    );
    `
    _, err := db.Exec(sqlStmt)
    return err
}

// AddTool adds a new tool to the database.
func AddTool(tool Tool) (int64, error) {
    tx, err := db.Begin()
    if err != nil {
        return 0, err
    }

    // Marshal properties into JSON
    propsJSON, err := json.Marshal(tool.Properties)
    if err != nil {
        tx.Rollback()
        return 0, err
    }

    // Insert into tools table
    res, err := tx.Exec("INSERT INTO tools(name, type, properties) VALUES(?, ?, ?)", tool.Name, tool.Type, string(propsJSON))
    if err != nil {
        tx.Rollback()
        return 0, err
    }
    toolID, err := res.LastInsertId()
    if err != nil {
        tx.Rollback()
        return 0, err
    }

    // Handle machine associations
    for _, machineName := range tool.Machines {
        var machineID int64
        // Find or create machine
        err := tx.QueryRow("SELECT id FROM machines WHERE name = ?", machineName).Scan(&machineID)
        if err == sql.ErrNoRows {
            res, err := tx.Exec("INSERT INTO machines(name) VALUES(?)", machineName)
            if err != nil {
                tx.Rollback()
                return 0, err
            }
            machineID, err = res.LastInsertId()
            if err != nil {
                tx.Rollback()
                return 0, err
            }
        } else if err != nil {
            tx.Rollback()
            return 0, err
        }

        // Map tool to machine
        _, err = tx.Exec("INSERT INTO tool_machine_map(tool_id, machine_id) VALUES(?, ?)", toolID, machineID)
        if err != nil {
            // Ignore if the mapping already exists
            log.Printf("Could not map tool %d to machine %d: %v", toolID, machineID, err)
        }
    }

    return toolID, tx.Commit()
}

// FindTools searches for tools based on a query.
// This is a basic implementation; it can be expanded with more filters.
func FindTools(query string) ([]Tool, error) {
    // For now, a simple name search
    rows, err := db.Query(`
        SELECT t.id, t.name, t.type, t.properties
        FROM tools t
        WHERE t.name LIKE ?
    `, "%"+query+"%")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var tools []Tool
    for rows.Next() {
        var t Tool
        var propsJSON string
        if err := rows.Scan(&t.ID, &t.Name, &t.Type, &propsJSON); err != nil {
            return nil, err
        }
        if err := json.Unmarshal([]byte(propsJSON), &t.Properties); err != nil {
            return nil, err
        }
        // You would also query and populate the t.Machines slice here
        tools = append(tools, t)
    }

    return tools, nil
}