package main

import "fmt"

func bestStockProfit(prices []int) int {
	minPrice := prices[0]
	maxProfit := 0
	bestBuy := prices[0]
	for _, price := range prices {
		profit := price - minPrice
		if profit > maxProfit {
			maxProfit = profit
			bestBuy = minPrice
		}
		if price < minPrice {
			minPrice = price
		}
	}
	return bestBuy
}

func main() {
	fmt.Println(bestStockProfit([]int{7, 8, 3, 10, 8}))
	fmt.Println(bestStockProfit([]int{5, 12, 11, 12, 10}))
	fmt.Println(bestStockProfit([]int{7, 18, 27, 10, 29}))
	fmt.Println(bestStockProfit([]int{20, 17, 15, 14, 10}))
}
