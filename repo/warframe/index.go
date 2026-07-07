package warframe

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ulikunitz/xz/lzma"
)

type Index []string

func GetIndex(ctx context.Context) (Index, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://origin.warframe.com/PublicExport/index_en.txt.lzma", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch index: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	lzmaReader, err := lzma.NewReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to create lzma reader: %w", err)
	}

	index, err := io.ReadAll(lzmaReader)
	if err != nil {
		return nil, fmt.Errorf("failed to read index: %w", err)
	}

	return Index(strings.Split(string(index), "\r\n")), nil
}

func (i Index) GetURL(key string) (*url.URL, error) {
	for _, line := range i {
		if strings.HasPrefix(line, key) {
			return url.Parse(fmt.Sprintf("http://content.warframe.com/PublicExport/Manifest/%s", line))
		}
	}
	return nil, fmt.Errorf("key not found in index: %s", key)
}

func GetExport[T Exported](i Index, key string) (T, error) {
	manifestURL, err := i.GetURL("Export" + key)
	if err != nil {
		var zero T
		return zero, err
	}

	resp, err := http.Get(manifestURL.String())
	if err != nil {
		var zero T
		return zero, fmt.Errorf("failed to fetch manifest: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var zero T
		return zero, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var manifest T
	err = json.NewDecoder(resp.Body).Decode(&manifest)
	if err != nil {
		var zero T
		return zero, fmt.Errorf("failed to decode manifest: %w", err)
	}

	return manifest, nil
}
