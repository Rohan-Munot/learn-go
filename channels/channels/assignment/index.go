// Fix the waitForDBs function. It should pause execution until it receives a token for each of the numDBs databases from the dbChan channel.

package main

func waitForDBs(numDBs int, dbChan chan struct{}) {
	for range numDBs {
		<-dbChan
	}
}
