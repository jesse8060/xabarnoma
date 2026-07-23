package redis

import (
	goredis "github.com/redis/go-redis/v9"
)

func New(url string) *goredis.Client {
	opt, err := goredis.ParseURL(url)
	if err != nil {
		panic(err)
	}

	return goredis.NewClient(opt)
}
