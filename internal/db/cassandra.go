package db

import (
	"github.com/gocql/gocql"
	"log"
	"time"
)

func NewSession(hosts []string, keyspace string) (*gocql.Session, error) {
	cluster := gocql.NewCluster(hosts...)
	cluster.Keyspace = keyspace
	cluster.Consistency = gocql.Quorum
	cluster.NumConns = 2
	cluster.Timeout = 5 * time.Second
	cluster.ConnectTimeout = 5 * time.Second

	session, err := cluster.CreateSession()
	if err != nil {
		return nil, err
	}
	log.Printf("connected to cassandra keyspace=%s hosts=%v", keyspace, hosts)
	return session, nil
}
