package casbin

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/log"
	"context"
	"errors"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/casbin/casbin/v2/persist"
	mongodbadapter "github.com/casbin/mongodb-adapter/v3"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const modelText = `
[request_definition]
r = id, object, action

[policy_definition]
p = id, object, action, subject
[role_definition]
g = _, _
[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = r.id == p.id && r.object == p.object && r.action == p.action
`

// CustomAdapter is a custom adapter for casbin
type CustomAdapter struct {
	mongoAdapter persist.Adapter
	isMongo      bool
	redisAdapter persist.Adapter
	redisClient  db.RedisClient
}

type casbinEnforcer struct {
	*casbin.SyncedCachedEnforcer
}

var (
	casbinInstance   *casbinEnforcer
	casbinPubChannel = "casbin-policy-update"
)

// GetCasbin returns the casbin instance
func GetCasbin() *casbinEnforcer {
	return casbinInstance
}

// InitCasbin initializes casbin with a custom adapter
// if mongoOptions is nil, casbin will be just load policy from redis
func InitCasbin(rdb db.RedisClient, mongoClientOption *options.ClientOptions, mongoDBName string, interval *time.Ticker) error {

	ra := NewFromClient(rdb)

	customAdapter := &CustomAdapter{
		redisAdapter: ra,
		redisClient:  rdb,
	}
	if mongoClientOption != nil {
		ma, err := mongodbadapter.NewAdapterWithClientOption(mongoClientOption, mongoDBName, time.Second*5)
		if err != nil {
			return err
		}
		customAdapter.mongoAdapter = ma
		customAdapter.isMongo = true
	}

	mo, err := model.NewModelFromString(modelText)
	if err != nil {
		return err
	}
	e, err := casbin.NewSyncedCachedEnforcer(mo, customAdapter)
	if err != nil {
		return err
	}

	e.EnableAutoSave(true)

	casbinInstance = &casbinEnforcer{e}

	if err := casbinInstance.reloadCasbin(rdb, interval); err != nil {
		return err
	}

	if mongoClientOption != nil {
		if err := customAdapter.initPolicies(); err != nil {
			return err
		}
	}
	e.LoadPolicy()

	return nil

}

// LoadPolicy : Load policy from the adapter
func (a *CustomAdapter) LoadPolicy(m model.Model) error {
	return a.redisAdapter.LoadPolicy(m)
}

// SavePolicy : Save policy to the adapter
func (a *CustomAdapter) SavePolicy(m model.Model) error {
	if !a.isMongo {
		return errors.New("mongo adapter is not initialized")
	}
	// err := a.mongoAdapter.SavePolicy(m)
	// if err != nil {
	// 	return err
	// }
	//

	// err = a.redisAdapter.SavePolicy(m)
	// if err != nil {
	// 	return err
	// }

	// ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	// defer cancel()
	// a.redisClient.Publish(ctx, casbinPubChannel, "policy updated").Err()
	// //subscribers will be check policy by interval (no need return error)
	// return nil

	return nil
}

// AddPolicy : Add policy to the adapter
func (a *CustomAdapter) AddPolicy(sec string, ptype string, rule []string) error {
	if !a.isMongo {
		return errors.New("mongo adapter is not initialized")
	}

	err := a.mongoAdapter.AddPolicy(sec, ptype, rule)
	if err != nil {
		return err
	}

	err = a.redisAdapter.AddPolicy(sec, ptype, rule)
	if err != nil {
		a.mongoAdapter.RemovePolicy(sec, ptype, rule)
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	a.redisClient.Publish(ctx, casbinPubChannel, "policy updated").Err()
	return nil
}

// RemovePolicy : Remove policy from the adapter
func (a *CustomAdapter) RemovePolicy(sec string, ptype string, rule []string) error {
	if !a.isMongo {
		return errors.New("mongo adapter is not initialized")
	}
	// Remove policy from MongoDB
	err := a.mongoAdapter.RemovePolicy(sec, ptype, rule)
	if err != nil {
		return err
	}

	err = a.redisAdapter.RemovePolicy(sec, ptype, rule)
	if err != nil {
		a.mongoAdapter.AddPolicy(sec, ptype, rule)
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	a.redisClient.Publish(ctx, casbinPubChannel, "policy updated").Err()
	return nil
}

// RemoveFilteredPolicy :Remove filtered policy from the adapter
func (a *CustomAdapter) RemoveFilteredPolicy(sec string, ptype string, fieldIndex int, fieldValues ...string) error {
	if !a.isMongo {
		return errors.New("mongo adapter is not initialized")
	}
	// Remove filtered policy from MongoDB
	// err := a.mongoAdapter.RemoveFilteredPolicy(sec, ptype, fieldIndex, fieldValues...)
	// if err != nil {
	// 	return err
	// }

	// // Remove filtered policy from Redis
	// err = a.redisAdapter.RemoveFilteredPolicy(sec, ptype, fieldIndex, fieldValues...)
	// if err != nil {
	// 	a.mongoAdapter.AddPolicy(sec, ptype, fieldValues)
	// 	return err
	// }

	// ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	// defer cancel()
	// a.redisClient.Publish(ctx, casbinPubChannel, "policy updated").Err()

	return nil
}

func (e *casbinEnforcer) reloadCasbin(redisClint db.RedisClient, interval *time.Ticker) error {

	subscriber := redisClint.Subscribe(context.Background(), casbinPubChannel)
	// Wait for confirmation that the subscription is created
	if _, err := subscriber.Receive(context.Background()); err != nil {
		return err
	}
	go func() {
		for {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
			ctx = log.NewContextWithValue(ctx, "casbin reloader", "", "", 500, "", "", "casbin", "", "", "", "", time.Now())
			defer cancel()
			_, err := subscriber.ReceiveMessage(context.Background())
			if err != nil {
				log.Error(ctx, "casbin reloader error subscribe : "+err.Error())
				continue
			}
			//subscribers will be check policy by interval (no need return error)
			if err := e.LoadPolicy(); err != nil {
				log.Error(ctx, "casbin reloader error load policy: "+err.Error())
			}
		}
	}()

	go func() {
		for range interval.C {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
			ctx = log.NewContextWithValue(ctx, "casbin reloader", "", "", 500, "", "", "casbin", "", "", "", "", time.Now())
			defer cancel()
			if err := e.LoadPolicy(); err != nil {
				log.Error(ctx, "casbin reloader error load policy: "+err.Error())

			}
		}
	}()

	return nil
}

func (a *CustomAdapter) initPolicies() error {
	newModel := casbinInstance.GetModel().Copy()

	err := a.mongoAdapter.LoadPolicy(newModel)
	if err != nil {
		return err
	}

	// Save all policies to Redis
	err = a.redisAdapter.SavePolicy(newModel)
	if err != nil {
		return err
	}

	return nil
}
