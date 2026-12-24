package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

func getInput(reader *bufio.Reader, message string) string {
	fmt.Print(message)
	value, _ := reader.ReadString('\n')
	return strings.TrimSpace(value)
}

// Escape special characters in vCard fields
func escapeVCard(value string) string {
	value = strings.ReplaceAll(value, "\\", "\\\\")
	value = strings.ReplaceAll(value, "\n", "\\n")
	value = strings.ReplaceAll(value, ",", "\\,")
	value = strings.ReplaceAll(value, ";", "\\;")
	return value
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("===== CONTACT QR CODE GENERATOR =====")

	name := getInput(reader, "Enter your name: ")
	phone := getInput(reader, "Enter mobile number: ")
	email := getInput(reader, "Enter email: ")
	company := getInput(reader, "Enter company: ")
	street := getInput(reader, "Enter street: ")
	city := getInput(reader, "Enter city: ")
	state := getInput(reader, "Enter state: ")
	pincode := getInput(reader, "Enter pincode: ")
	country := getInput(reader, "Enter country: ")

	// Create vCard contact data
	vcard := fmt.Sprintf(
		"BEGIN:VCARD\r\n"+
			"VERSION:3.0\r\n"+
			"FN:%s\r\n"+
			"TEL;TYPE=CELL:%s\r\n"+
			"EMAIL:%s\r\n"+
			"ORG:%s\r\n"+
			"ADR;TYPE=HOME:;;%s;%s;%s;%s;%s\r\n"+
			"END:VCARD",
		escapeVCard(name),
		escapeVCard(phone),
		escapeVCard(email),
		escapeVCard(company),
		escapeVCard(street),
		escapeVCard(city),
		escapeVCard(state),
		escapeVCard(pincode),
		escapeVCard(country),
	)

	// Generate QR code
	err := qrcode.WriteFile(
		vcard,
		qrcode.Medium,
		512,
		"contact.png",
	)

	if err != nil {
		fmt.Println("Error generating QR:", err)
		return
	}

	fmt.Println("\nQR Code generated successfully!")
	fmt.Println("File saved as: contact.png")
	fmt.Println("Scan this QR code to view your contact.")
}
