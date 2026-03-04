package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"yappa-go/internal/app"
)

func main() {
	start := time.Now()

	fmt.Println(`
 __  __   ________   ______   ______   ________      
/_/\/_/\ /_______/\ /_____/\ /_____/\ /_______/\     
\ \ \ \ \\::: _  \ \\:::_ \ \\:::_ \ \\::: _  \ \    
 \:\_\ \ \\::(_)  \ \\:(_) \ \\:(_) \ \\::(_)  \ \   
  \::::_\/ \:: __  \ \\: ___\/ \: ___\/ \:: __  \ \  
    \::\ \  \:.\ \  \ \\ \ \    \ \ \    \:.\ \  \ \ 
     \__\/   \__\/\__\/ \_\/     \_\/     \__\/\__\/ 
`)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	a := app.NewApp(":8080")

	log.Printf("App initialized in %s", time.Since(start))

	log.Println("Starting server on :8080")
	if err := a.Run(ctx); err != nil {
		log.Println("Server stopped:", err)
	}
}
