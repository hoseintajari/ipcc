package db

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/bsm/redislock"
	"github.com/cenkalti/backoff/v4"
	"github.com/go-redis/redismock/v9"
	"github.com/redis/go-redis/v9"
)

// RedisConfig use for redis Connection
type RedisConfig struct {
	Address          []string `json:"address" yaml:"address"`
	MasterName       string   `json:"masterName" yaml:"masterName"`
	User             string   `json:"user" yaml:"user"`
	SentinelUserName string   `json:"sentinelUserName" yaml:"sentinelUserName"`
	SentinelPassword string   `json:"sentinelPassword" yaml:"sentinelPassword"`
	Password         string   `json:"password" yaml:"password"`
	Network          string   `json:"network" yaml:"network"`
	ConnType         string   `json:"connType" yaml:"connType"`
	RedisDB          []struct {
		Name  string `json:"name" yaml:"name"`
		DB    string `json:"db" yaml:"db"`
		Flush bool   `json:"flush" yaml:"flush"`
	} `json:"redisDB" yaml:"redisDB"`
}

// redis db connections
var redisDBs = new(redisConnections)

// RedisClient interface
type RedisClient interface {
	Get(ctx context.Context, key string) *redis.StringCmd
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd
	FlushAll(ctx context.Context) *redis.StatusCmd
	Eval(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd
	EvalSha(ctx context.Context, sha1 string, keys []string, args ...interface{}) *redis.Cmd
	EvalRO(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd
	EvalShaRO(ctx context.Context, sha1 string, keys []string, args ...interface{}) *redis.Cmd
	Ping(ctx context.Context) *redis.StatusCmd
	FlushDB(ctx context.Context) *redis.StatusCmd
	LRange(ctx context.Context, key string, start, stop int64) *redis.StringSliceCmd
	Publish(ctx context.Context, channel string, message interface{}) *redis.IntCmd
	Subscribe(ctx context.Context, channels ...string) *redis.PubSub
	Pipelined(ctx context.Context, fn func(redis.Pipeliner) error) ([]redis.Cmder, error)
	Del(ctx context.Context, keys ...string) *redis.IntCmd
	RPush(ctx context.Context, key string, values ...interface{}) *redis.IntCmd
	LRem(ctx context.Context, key string, count int64, value interface{}) *redis.IntCmd
	ScriptExists(ctx context.Context, hashes ...string) *redis.BoolSliceCmd
	ScriptLoad(ctx context.Context, script string) *redis.StringCmd
	BLPop(ctx context.Context, timeout time.Duration, keys ...string) *redis.StringSliceCmd
	XAdd(ctx context.Context, a *redis.XAddArgs) *redis.StringCmd
	XRead(ctx context.Context, a *redis.XReadArgs) *redis.XStreamSliceCmd
	XAck(ctx context.Context, stream, group string, ids ...string) *redis.IntCmd
	Scan(ctx context.Context, cursor uint64, match string, count int64) *redis.ScanCmd
	Keys(ctx context.Context, prefix string) *redis.StringSliceCmd
}

type clientObjects struct {
	Client RedisClient
}

type clusterClient struct {
	client *redis.ClusterClient
	prefix string
}

// redisConnections map all db names
type redisConnections struct {
	connections map[string]*clientObjects
}

// Clear cache
func (r *redisConnections) Clear() error {
	ctx := context.Background()
	for name, c := range r.connections {
		if strings.Contains(name, "config") {
			continue
		}
		if err := c.Client.FlushAll(ctx).Err(); err != nil {
			return err
		}
	}
	return nil
}

// GETRedisDB db connection by name
func GETRedisDB(name string) (*clientObjects, error) {
	c, ok := redisDBs.connections[name]
	if !ok {
		return nil, errors.New("not found, name: " + name)
	}
	return c, nil
}

// GETRedisDB db connection by name
func GETRedisDBs() *redisConnections {

	return redisDBs
}

// ConnectToRedis : Connect to redis
func ConnectToRedis(conf RedisConfig) error {
	switch conf.ConnType {
	case "stand-alone":
		return connectRedis(conf)
	case "cluster":
		return connectClusterRedis(conf)
	case "sentinel-cluster":
		return connectClusterSentinelRedis(conf)
	case "sentinel":
		return connectSentinelRedis(conf)
	default:
		return errors.New("invalid connection type")
	}
}

// connectRedis : Connect to redis
func connectRedis(conf RedisConfig) error {
	redisDBs.connections = map[string]*clientObjects{}
	ctx := context.Background()
	if len(conf.Address) != 1 {
		return errors.New("invalid address len")
	}
	uri := fmt.Sprintf("redis://%s:%s@%s", conf.User, conf.Password, conf.Address[0])
	for _, r := range conf.RedisDB {
		tmp := uri + "/" + r.DB
		opt, err := parseURI(tmp, conf.Network)
		if err != nil {
			return err
		}
		c := redis.NewClient(opt)
		if r.Flush {
			c.FlushDB(context.Background())
		}
		if _, err := c.Ping(ctx).Result(); err != nil {
			return err
		}

		redisDBs.connections[r.Name] = &clientObjects{
			Client: c,
		}
	}

	return nil
}

func parseURI(uri string, network string) (*redis.Options, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return nil, err
	}

	o := &redis.Options{Network: network}

	_, o.Password = getUserPassword(u)

	if len(u.Query()) > 0 {
		return nil, errors.New("redis: no options supported")
	}

	h, p, err := net.SplitHostPort(u.Host)
	if err != nil {
		h = u.Host
	}
	if h == "" {
		h = "localhost"
	}
	if p == "" {
		p = "6379"
	}
	o.Addr = net.JoinHostPort(h, p)

	f := strings.FieldsFunc(u.Path, func(r rune) bool {
		return r == '/'
	})
	db := 0
	switch len(f) {
	case 0:
		db = 0
	case 1:
		if db, err = strconv.Atoi(f[0]); err != nil {
			return nil, fmt.Errorf("redis: invalid database number: %q", f[0])
		}
	default:
		return nil, fmt.Errorf("redis: invalid URL path: %s", u.Path)
	}

	o.DB = db

	return o, nil
}

func getUserPassword(u *url.URL) (string, string) {
	var user, password string
	if u.User != nil {
		user = u.User.Username()
		if p, ok := u.User.Password(); ok {
			password = p
		}
	}
	return user, password
}

// Lock lock key in redis db
func (c *clientObjects) Lock(key string, ttl time.Duration) (*redislock.Lock, error) {
	locker := redislock.New(c.Client)
	var lock *redislock.Lock
	var err error
	bo := backoff.NewExponentialBackOff()
	bo.MaxElapsedTime = 15 * time.Second
	err = backoff.Retry(func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		lock, err = locker.Obtain(ctx, key, ttl, nil)
		if err != nil {
			return err
		}

		return nil
	}, bo)

	if err != nil {
		return nil, err
	}

	return lock, nil
}

// PingRedis ping redis
func PingRedis() error {
	for _, c := range redisDBs.connections {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if _, err := c.Client.Ping(ctx).Result(); err != nil {
			return err
		}
	}

	return nil
}

func connectSentinelRedis(conf RedisConfig) error {
	redisDBs.connections = map[string]*clientObjects{}
	op := redis.FailoverOptions{
		MasterName:       conf.MasterName,
		SentinelAddrs:    conf.Address,
		SentinelUsername: conf.SentinelUserName,
		SentinelPassword: conf.SentinelPassword,
		Username:         conf.User,
		Password:         conf.Password,
	}

	for _, db := range conf.RedisDB {
		d, err := strconv.Atoi(db.DB)
		if err != nil {
			return errors.New("invalid db number")
		}
		op.DB = d
		c := redis.NewFailoverClient(&op)

		if db.Flush {
			c.FlushDB(context.Background())
		}
		if _, err := c.Ping(context.Background()).Result(); err != nil {
			return err
		}
		redisDBs.connections[db.Name] = &clientObjects{
			Client: c,
		}
	}

	return nil

}

func connectClusterSentinelRedis(conf RedisConfig) error {
	redisDBs.connections = map[string]*clientObjects{}
	op := redis.FailoverOptions{
		MasterName:       conf.MasterName,
		SentinelAddrs:    conf.Address,
		SentinelUsername: conf.SentinelUserName,
		SentinelPassword: conf.SentinelPassword,
		Username:         conf.User,
		Password:         conf.Password,
	}

	c := redis.NewFailoverClusterClient(&op)
	if _, err := c.Ping(context.Background()).Result(); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := c.ForEachShard(ctx, func(ctx context.Context, client *redis.Client) error {
		return client.Ping(ctx).Err()
	})
	if err != nil {
		return err
	}
	for _, db := range conf.RedisDB {
		redisDBs.connections[db.Name] = &clientObjects{
			Client: &clusterClient{client: c, prefix: db.Name + "-"},
		}
	}

	return nil

}

func connectClusterRedis(conf RedisConfig) error {
	redisDBs.connections = map[string]*clientObjects{}
	op := redis.ClusterOptions{
		Addrs:    conf.Address,
		Username: conf.User,
		Password: conf.Password,
	}

	c := redis.NewClusterClient(&op)
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	err := c.ForEachShard(ctx, func(ctx context.Context, client *redis.Client) error {
		return client.Ping(ctx).Err()
	})
	if err != nil {
		return err
	}
	for _, db := range conf.RedisDB {
		redisDBs.connections[db.Name] = &clientObjects{
			Client: &clusterClient{client: c, prefix: db.Name + "-"},
		}
	}

	return nil

}

func (redisDB *clientObjects) MockDB() redismock.ClientMock {

	db, mock := redismock.NewClientMock()
	redisDB.Client = db
	return mock
}
