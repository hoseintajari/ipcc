package db

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

func (c *clusterClient) Get(ctx context.Context, key string) *redis.StringCmd {
	key = c.prefix + key
	return c.client.Get(ctx, key)
}

func (c *clusterClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd {
	key = c.prefix + key
	return c.client.Set(ctx, key, value, expiration)
}

func (c *clusterClient) FlushAll(ctx context.Context) *redis.StatusCmd {
	return c.client.FlushAll(ctx)
}

// func (c *clusterClient) Eval(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd {
// 	for i := 0; i < len(keys); i++ {
// 		keys[i] = c.prefix + keys[i]
// 	}
// 	return c.client.Eval(ctx, script, keys, args...)
// }

// func (c *clusterClient) EvalSha(ctx context.Context, sha1 string, keys []string, args ...interface{}) *redis.Cmd {
// 	for i := 0; i < len(keys); i++ {
// 		keys[i] = c.prefix + keys[i]
// 	}
// 	return c.client.EvalSha(ctx, sha1, keys, args...)
// }

// func (c *clusterClient) EvalRO(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd {
// 	for i := 0; i < len(keys); i++ {
// 		keys[i] = c.prefix + keys[i]
// 	}
// 	return c.client.EvalRO(ctx, script, keys, args...)
// }

func (c *clusterClient) Eval(ctx context.Context, sha1 string, keys []string, args ...interface{}) *redis.Cmd {
	if len(keys) != 1 {
		return redis.NewCmdResult(nil, errors.New("key len is wrong"))
	}
	return c.client.Eval(ctx, sha1, keys, args...)

}

func (c *clusterClient) EvalSha(ctx context.Context, sha1 string, keys []string, args ...interface{}) *redis.Cmd {
	if len(keys) != 1 {
		return redis.NewCmdResult(nil, errors.New("key len is wrong"))
	}
	return c.client.EvalSha(ctx, sha1, keys, args...)

}

func (c *clusterClient) EvalRO(ctx context.Context, sha1 string, keys []string, args ...interface{}) *redis.Cmd {
	if len(keys) != 1 {
		return redis.NewCmdResult(nil, errors.New("key len is wrong"))
	}
	return c.client.EvalRO(ctx, sha1, keys, args...)

}

func (c *clusterClient) EvalShaRO(ctx context.Context, sha1 string, keys []string, args ...interface{}) *redis.Cmd {
	if len(keys) != 1 {
		return redis.NewCmdResult(nil, errors.New("key len is wrong"))
	}
	return c.client.EvalShaRO(ctx, sha1, keys, args...)

}

func (c *clusterClient) Ping(ctx context.Context) *redis.StatusCmd {

	err := c.client.ForEachShard(ctx, func(ctx context.Context, client *redis.Client) error {
		return client.Ping(ctx).Err()
	})

	return redis.NewStatusResult("", err)
}

func (c *clusterClient) FlushDB(ctx context.Context) *redis.StatusCmd {
	err := c.client.ForEachShard(ctx, func(ctx context.Context, client *redis.Client) error {
		return client.FlushDB(ctx).Err()
	})
	return redis.NewStatusResult("", err)

}

func (c *clusterClient) LRange(ctx context.Context, key string, start, stop int64) *redis.StringSliceCmd {
	key = c.prefix + key
	return c.client.LRange(ctx, key, start, stop)
}

func (c *clusterClient) Publish(ctx context.Context, channel string, message interface{}) *redis.IntCmd {
	return c.client.Publish(ctx, channel, message)
}

func (c *clusterClient) Subscribe(ctx context.Context, channels ...string) *redis.PubSub {
	return c.client.Subscribe(ctx, channels...)
}
func (c *clusterClient) Pipelined(ctx context.Context, fn func(redis.Pipeliner) error) ([]redis.Cmder, error) {
	return c.client.Pipelined(ctx, fn)
}

func (c *clusterClient) Del(ctx context.Context, keys ...string) *redis.IntCmd {
	for i := 0; i < len(keys); i++ {
		keys[i] = c.prefix + keys[i]
		if res := c.client.Del(ctx, keys[i]); res.Err() != nil {
			return res
		}
	}

	return redis.NewIntResult(int64(len(keys)), nil)
}

func (c *clusterClient) RPush(ctx context.Context, key string, values ...interface{}) *redis.IntCmd {
	key = c.prefix + key
	return c.client.RPush(ctx, key, values...)
}

func (c *clusterClient) LRem(ctx context.Context, key string, count int64, value interface{}) *redis.IntCmd {
	key = c.prefix + key
	return c.client.LRem(ctx, key, count, value)
}
func (c *clusterClient) ScriptExists(ctx context.Context, hashes ...string) *redis.BoolSliceCmd {
	results := make([]bool, len(hashes))
	err := c.client.ForEachShard(ctx, func(ctx context.Context, client *redis.Client) error {
		cmd := client.ScriptExists(ctx, hashes...)
		if cmd.Err() != nil {
			return cmd.Err()
		}
		for i, exists := range cmd.Val() {
			results[i] = results[i] || exists
			results = append(results, exists)
		}
		return nil
	})
	if err != nil {
		return redis.NewBoolSliceResult(results, nil)
	}
	return redis.NewBoolSliceResult(results, nil)
}
func (c *clusterClient) ScriptLoad(ctx context.Context, script string) *redis.StringCmd {

	return c.client.ScriptLoad(ctx, script)
}

func (c *clusterClient) BLPop(ctx context.Context, timeout time.Duration, keys ...string) *redis.StringSliceCmd {

	for i := 0; i < len(keys); i++ {
		keys[i] = c.prefix + keys[i]
	}
	return c.client.BLPop(ctx, timeout, keys...)
}

func (c *clusterClient) XAdd(ctx context.Context, a *redis.XAddArgs) *redis.StringCmd {
	return c.client.XAdd(ctx, a)
}

func (c *clusterClient) XRead(ctx context.Context, a *redis.XReadArgs) *redis.XStreamSliceCmd {
	return c.client.XRead(ctx, a)
}

func (c *clusterClient) XAck(ctx context.Context, stream, group string, ids ...string) *redis.IntCmd {
	for i := 0; i < len(ids); i++ {
		if err := c.client.XAck(ctx, stream, group, ids[i]); err.Err() != nil {
			return err
		}
	}
	return redis.NewIntResult(int64(len(ids)), nil)
}

func (c *clusterClient) Scan(ctx context.Context, cursor uint64, match string, count int64) *redis.ScanCmd {
	resp := new(redis.ScanCmd)
	match = c.prefix + match
	keys := []string{}
	err := c.client.ForEachShard(ctx, func(ctx context.Context, client *redis.Client) error {
		tmp := client.Scan(ctx, cursor, match, count)
		if tmp.Err() != nil {
			return tmp.Err()
		}
		k, _ := tmp.Val()
		for i := 0; i < len(k); i++ {
			cutString, _ := strings.CutPrefix(k[i], c.prefix)
			keys = append(keys, cutString)
		}
		return nil
	})
	if err != nil {
		resp.SetErr(err)
		return resp
	}

	resp.SetVal(keys, cursor)

	return resp
}

func (c *clusterClient) Keys(ctx context.Context, prefix string) *redis.StringSliceCmd {
	keys := []string{}
	resp := new(redis.StringSliceCmd)
	err := c.client.ForEachShard(ctx, func(ctx context.Context, client *redis.Client) error {
		tmp := client.Keys(ctx, prefix)
		if tmp.Err() != nil {
			return tmp.Err()
		}
		for i := 0; i < len(tmp.Val()); i++ {
			cutString, _ := strings.CutPrefix(tmp.Val()[i], c.prefix)
			keys = append(keys, cutString)
		}
		return nil
	})
	if err != nil {
		resp.SetErr(err)
		return resp
	}

	resp.SetVal(keys)
	return resp
}
