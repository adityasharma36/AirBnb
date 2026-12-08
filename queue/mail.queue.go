package queue

import (
	"goMod/config"

	"github.com/taskforcesh/bullmq-go"
	"github.com/taskforcesh/bullmq-go/redisbackend"
)

// import { Queue } from "bullmq";
// import { getRedisConnObj } from "../config/redis.config";

// export const MAILER_QUEUE  = "queue-mailer"

// export const mailerQueue = new Queue(MAILER_QUEUE,{

//     connection:getRedisConnObj()

// })

 var MailerQueue *bullmq.Queue
func InitMailerQueue() error {
	
	backend := redisbackend.New(redisbackend.Options{
		Client: config.Rdb,
	})
	q,err := bullmq.NewQueue(config.GetString("MAILER_QUEUE", "queue-mailer"),&bullmq.QueueOptions{
		Backend: backend,
	})
	if err != nil{
		return err;
	}
	MailerQueue = q;

	return nil;
}