package suricata

import (
	"fmt"
	"io"
	"net/http"
)

func testTraffic() error {
	resp, err := http.Get("http://testmynids.org/uid/index.html")
	if err != nil {
		return fmt.Errorf("测试页打不开: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 256))
	return nil
}
