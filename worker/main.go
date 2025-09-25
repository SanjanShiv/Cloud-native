package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/google/uuid"
    "github.com/redis/go-redis/v9"
)

var (
    rdb *redis.Client
    ctx = context.Background()
)

type Job struct {
    ID      string `json:"id"`
    Type    string `json:"type"`
    Payload string `json:"payload"`
    Created int64  `json:"created"`
}

func main() {
    redisAddr := getenv("REDIS_ADDR", "redis:6379")
    rdb = redis.NewClient(&redis.Options{
        Addr: redisAddr,
    })

    if err := rdb.Ping(ctx).Err(); err != nil {
        log.Fatalf("redis ping: %v", err)
    }

    log.Println("worker started, polling jobs...")
    for {
        // BRPOP blocks and returns last element from list "jobs"
        res, err := rdb.BRPop(ctx, 5*time.Second, "jobs").Result()
        if err == redis.Nil {
            // no job, loop
            continue
        } else if err != nil {
            log.Printf("redis brpop error: %v", err)
            time.Sleep(2 * time.Second)
            continue
        }

        // BRPop returns [listName, value]
        if len(res) < 2 {
            continue
        }
        raw := res[1]
        var job Job
        if err := json.Unmarshal([]byte(raw), &job); err != nil {
            log.Printf("unmarshal job: %v", err)
            continue
        }

        // process job
        process(job)
    }
}

func process(job Job) {
    log.Printf("processing job id=%s type=%s payload=%s", job.ID, job.Type, job.Payload)
    // Simulate processing; amend to call external services, do heavy work, store results
    time.Sleep(2 * time.Second)

    // write result into a Redis list "results"
    resKey := fmt.Sprintf("result:%s", job.ID)
    rdb.Set(ctx, resKey, fmt.Sprintf("done:%s", job.ID), time.Hour)
    log.Printf("job %s completed", job.ID)
}

func enqueueExample() error {
    // not used by worker — shown for reference how to enqueue
    job := Job{
        ID:      uuid.New().String(),
        Type:    "simple",
        Payload: "hello",
        Created: time.Now().Unix(),
    }
    raw, _ := json.Marshal(job)
    return rdb.LPush(ctx, "jobs", raw).Err()
}

func getenv(k, d string) string {
    if v := os.Getenv(k); v != "" {
        return v
    }
    return d
}
