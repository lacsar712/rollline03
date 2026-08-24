package roll

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

func PostOutbound(ctx context.Context, endpoint string, payload []byte) error {
	client := &http.Client{Timeout: 3 * time.Second}
	// 绑定调度 ctx：cancel 时即时中断 in-flight round-trip，释放 L2 连接，
	// 而非磨满 client.Timeout 窗口。
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("X-rollline-Entity", "Roll")
	resp, err := client.Do(req)
	if err != nil {
		return WrapRetryable("outbound", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode >= 500 {
		return WrapRetryable("outbound", fmt.Errorf("status %d", resp.StatusCode))
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("outbound client error: %d", resp.StatusCode)
	}
	return nil
}
