package main

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestOnlineSeal(t *testing.T) {
	oldClient, oldSeed, oldVersion, oldSent, oldPause := onlineClient, onlineSealSeed, onlineVersion, onlineLiveSent, onlineLivePause
	defer func() {
		onlineClient, onlineSealSeed, onlineVersion, onlineLiveSent, onlineLivePause = oldClient, oldSeed, oldVersion, oldSent, oldPause
	}()
	reply := &onlineReply{code: 426}
	onlineClient, onlineVersion, onlineLiveSent, onlineLivePause = &http.Client{Transport: reply}, "0.9.2", map[string]onlineBeat{}, time.Time{}
	key := strings.Repeat("x", 43)

	// Without the key of an official package nothing is sent along.
	for _, seed := range []string{"", "kaputt", base64.RawURLEncoding.EncodeToString(make([]byte, 31))} {
		onlineSealSeed = seed
		_ = onlineSend(context.Background(), key, []onlineJob{})
		if v := reply.seen[len(reply.seen)-1].Header.Get("X-ItzStats-Seal"); v != "" {
			t.Fatal(seed, v)
		}
	}

	// Fixed example, the server checks the same one.
	onlineSealSeed = base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("s", ed25519.SeedSize)))
	_ = onlineSend(context.Background(), key, []onlineJob{})
	r := reply.seen[len(reply.seen)-1]
	body, _ := io.ReadAll(r.Body)
	seal := r.Header.Get("X-ItzStats-Seal")
	const want = "1._sFChnP2r-iSZLOAc0SuiyadElpQOFUgJofbWnEoV58.3x_ynUGkMY3epyNsr_1njI1SQyGF5YV1ygUxRAVB09aLiyCe8HX_7fZuBIRlV4f2LFyRLwTkr7rpGL3M7kNvCg"
	if string(body) != `{"jobs":[]}` || seal != want {
		t.Fatal(string(body), seal)
	}
	if strings.Contains(seal, onlineSealSeed) {
		t.Fatal("secret half sent")
	}

	// Running prints and their removal are signed as well, each for its own request.
	at := time.Unix(1700000000, 0)
	onlineLive(context.Background(), key, []Job{{ID: "a", SN: "p", State: "RUNNING", Start: at.Unix() - 60, Last: at.Unix()}}, at)
	live := reply.seen[len(reply.seen)-1].Header.Get("X-ItzStats-Seal")
	_, _ = onlineSendLive(context.Background(), key, "DELETE", nil)
	gone := reply.seen[len(reply.seen)-1].Header.Get("X-ItzStats-Seal")
	if live == "" || gone == "" || live == gone || live == seal {
		t.Fatal(live, gone)
	}
}
