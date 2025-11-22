package main


import (
	//"context"
	"flag"
	"log"

	tgClient "read-adviser-bot/clients/telegram"
	"read-adviser-bot/consumer/event_consumer"
	"read-adviser-bot/events/telegram"
	//"read-adviser-bot/storage/sqlite"
	"read-adviser-bot/storage/files"
)




const (

	tgBotHost = "api.telegram.org"
	storagePath = "storage"
	batchSize = 100
)



func main() {
	

	
    // token = flags.Get(token)
	
	
     eventsProcessor := telegram.New(
		tgClient.New(tgBotHost, mustToken()),
	    files.New(storagePath),
	 )
		log.Print("service started")
		
         consumer := event_consumer.New(eventsProcessor,eventsProcessor,batchSize)
		if err:= consumer.Start();err!=nil{
			log.Fatal("service is stopped",err)
		}

	// fetcher = fetcher.New()
	
	// proсessor = proсessor.New()

	// consumer.start(fetcher, processor)
}

func mustToken () string {
      
	// bot -tg-bot-token 'my token'
	token := flag.String(
		"tg-bot-token",
	      "", 
	    "token for access to telegram bot",
	)

   flag.Parse()

   if *token == " " {
	log.Fatal("token is not specified") //функция завершается при вызове фатал
   }
       return *token
	} 

