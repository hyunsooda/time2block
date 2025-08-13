package main

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"time"

	"github.com/kaiachain/kaia/blockchain/types"
	"github.com/kaiachain/kaia/client"
	"github.com/kaiachain/kaia/common"
)

const (
	LAYOUT              = "2006-01-02 15:04:05"
	KAIA_MAINNET_EN_URL = "https://public-en.node.kaia.io"
)

var DEFAULT_CONNECTION_TIMEOUT = time.Second * 5

func mustConvertToTargetZone(dateTimeString, zone string) (int64, error) {
	kst, err := time.LoadLocation(zone)
	if err != nil {
		panic(err)
	}
	t, err := time.ParseInLocation(LAYOUT, dateTimeString, kst)
	if err != nil {
		panic(err)
	}
	return t.Unix(), nil
}

func mustInitClient() *client.Client {
	ctx, cancel := context.WithTimeout(context.Background(), DEFAULT_CONNECTION_TIMEOUT)
	defer cancel()
	c, err := client.DialContext(ctx, KAIA_MAINNET_EN_URL)
	if err != nil {
		panic(err)
	}
	return c
}

func mustGetCurBlk(c *client.Client) *types.Block {
	curBlkNum, err := c.BlockNumber(context.Background())
	if err != nil {
		panic(err)
	}
	curBlk, err := c.BlockByNumber(context.Background(), new(big.Int).Sub(curBlkNum, common.Big1))
	if err != nil {
		panic(err)
	}
	return curBlk
}

func main() {
	if len(os.Args) != 3 {
		fmt.Println(`Usage: go run main.go "yyyy-mm-dd h:m:s" "<your time zone>" `)
		fmt.Println(`Example: go run main.go "2025-08-14 10:30:55" "Asia/Seoul" `)
		return
	}
	var (
		inputData = os.Args[1]
		zone      = os.Args[2]
	)
	userInputTimestamp, err := mustConvertToTargetZone(inputData, zone)
	if err != nil {
		fmt.Printf("Error converting string to timestamp: %v\n", err)
		return
	}

	var (
		c            = mustInitClient()
		curBlk       = mustGetCurBlk(c)
		curBlkNum    = curBlk.Number().Int64()
		blkTime      = curBlk.Time().Int64()
		timeDiff     = blkTime - userInputTimestamp
		targetBlkNum = curBlkNum - timeDiff
	)
	for {
		targetBlk, err := c.BlockByNumber(context.Background(), big.NewInt(targetBlkNum))
		if err != nil {
			panic(err)
		}
		targetBlkNumTimestamp := targetBlk.Time().Int64()
		if userInputTimestamp == targetBlkNumTimestamp {
			fmt.Printf("target block number = %d\n", targetBlkNum)
			return
		} else {
			timeDiff = userInputTimestamp - targetBlkNumTimestamp
			targetBlkNum = targetBlkNum + timeDiff
		}
	}
}
