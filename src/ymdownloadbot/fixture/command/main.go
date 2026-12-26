package main

import (
	"flag"
	"fmt"
	"log"
	"ymdownloadbot/fixture"
)

func main() {
	userCount := flag.Int("user-count", 3, "Number of users")
	userTokenCount := flag.Int("user-token-count", 3, "Number of user tokens")
	assetCount := flag.Int("asset-count", 3, "Number of assets")
	flag.Parse()

	userIDs, err := fixture.User(*userCount)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Generated user ids:", userIDs)

	tokenIDs, err := fixture.UserLLMToken(*userTokenCount)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Generated user token ids:", tokenIDs)

	assetIDs, err := fixture.Asset(*assetCount)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Generated asset ids:", assetIDs)
}
