package config

import (
    "os"
)

func GetDSN() string {
    // Example: user:password@tcp(127.0.0.1:3306)/article?charset=utf8mb4&parseTime=True&loc=Local
    dsn := os.Getenv("DSN")
    if dsn == "" {
        dsn = "root:@tcp(127.0.0.1:3306)/article?charset=utf8mb4&parseTime=True&loc=Local"
    }
    return dsn
}
