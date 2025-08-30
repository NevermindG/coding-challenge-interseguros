package nodeclient

import (
    "bytes"
    "encoding/json"
    "errors"
    "net/http"
    "time"
    "github.com/sony/gobreaker"
)

type StatsResponse struct {
    Max float64 `json:"max"`
    Min float64 `json:"min"`
    Sum float64 `json:"sum"`
    Count int   `json:"count"`
    Average float64 `json:"average"`
    Diagonal map[string]bool `json:"diagonal,omitempty"`
    Shape map[string][]int `json:"shape,omitempty"`
}

type req struct{ Q, R [][]float64 }

type Client struct{ http *http.Client; cb *gobreaker.CircuitBreaker }

func New() *Client {
    st := gobreaker.Settings{Name: "node-stats", Interval: time.Minute}
    return &Client{http: &http.Client{Timeout: 5 * time.Second}, cb: gobreaker.NewCircuitBreaker(st)}
}

func (c *Client) PostStats(url string, Q, R [][]float64) (*StatsResponse, error) {
    if url == "" { return nil, errors.New("NODE_API_URL vacío") }
    body, _ := json.Marshal(&req{Q: Q, R: R})

    op := func() (any, error) {
        for i:=0; i<3; i++ {
            resp, err := c.http.Post(url, "application/json", bytes.NewReader(body))
            if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
                defer resp.Body.Close()
                var out StatsResponse
                if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, err }
                return &out, nil
            }
            time.Sleep(time.Duration(100*(1<<i)) * time.Millisecond)
        }
        return nil, errors.New("falló POST stats tras reintentos")
    }

    v, err := c.cb.Execute(op)
    if err != nil { return nil, err }
    return v.(*StatsResponse), nil
}
