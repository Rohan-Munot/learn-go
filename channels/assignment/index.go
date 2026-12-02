// The sendReports function sends out a batch of reports to our clients and reports back how many were sent across a channel. It closes the channel when it's done.

// Complete the countReports function.

// Use an infinite for loop to read from the numSentCh channel.

// If the channel is closed and empty, break out of the loop.

// Otherwise, add the number of reports sent in this batch to your running total.

// After the loop, return the total number of reports sent.

package main

func countReports(numSentCh chan int) int {
	total := 0
	for {
		count, ok := <-numSentCh
		if !ok {
			break
		}
		total += count
	}
	return total
}

// don't touch below this line

func sendReports(numBatches int, ch chan int) {
	for i := 0; i < numBatches; i++ {
		numReports := i*23 + 32%17
		ch <- numReports
	}
	close(ch)
}
