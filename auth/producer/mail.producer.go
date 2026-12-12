package producer

import (
	"context"
	"fmt"
	config "goMod/config"
	"goMod/dto"
	"goMod/queue"
	"time"

	"github.com/taskforcesh/bullmq-go"
)

// export const MAILER_PAYLOAD = 'payload:mail'
// export const addEmailToQueue = async (payload:NotificationDTO) => {

//     await mailerQueue.add(MAILER_PAYLOAD,payload);
//     console.log(`Email added To Queue ${JSON.stringify(payload)}`);

// }

func SendConfirmationNotif(payload dto.NotificationDTO) error{
	ctx, cancel := context.WithTimeout(context.Background(),30*time.Second,
)
defer cancel()
	job,err := queue.MailerQueue.Add(ctx,config.GetString("MAILER_PAYLOAD","payload:mail"),payload,&bullmq.JobOptions{
		Attempts: bullmq.Int64(3),
		Backoff: &bullmq.Backoff{Type: bullmq.BackoffExponential,Delay: 1000},
	})
	if err != nil{
		return err;
	}
	fmt.Println("job done ",job.Name)
	return nil;
}