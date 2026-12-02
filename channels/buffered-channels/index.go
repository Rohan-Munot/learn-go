// Complete the addEmailsToQueue function. It should create a buffered channel with a buffer large enough to store all of the emails it's given. It should then write the emails to the channel in order, and finally return the channel.

package main

func addEmailsToQueue(emails []string) chan string {
	emailChannel := make(chan string, len(emails))

	for _, email := range emails {
		emailChannel <- email
	}

	return emailChannel
}
