//go:build integration

package itest

import (
	"context"
	"log"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/fujidaiti/paperdoll/server/localenv"
)

// The URL of the stub HTTP server, which the code under test uses as its
// outbound HTTP proxy.
var stubServerAddr *url.URL

func TestMain(m *testing.M) {
	code := func() int {
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()

		err := localenv.SetUp(ctx, localenv.LaunchOption{})
		defer func() {
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			if err := localenv.ShutDown(ctx); err != nil {
				log.Println(err)
			}
			cancel()
		}()
		if err != nil {
			log.Println(err)
			return 1
		}
		if err := localenv.Snapshot(ctx); err != nil {
			log.Println(err)
			return 1
		}
		stubServerAddr = localenv.Endpoints().StubURL

		return m.Run()
	}()

	os.Exit(code)
}
