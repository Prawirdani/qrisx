package main

import (
	"strconv"
)

type EmvTag string

const (
	Method           EmvTag = "01"
	PaymentProvider  EmvTag = "26"
	PaymentRegulator EmvTag = "51"
	MerchantCategory EmvTag = "52" // Merchant Category Code (MCC)
	Currency         EmvTag = "53" // ISO 4217 Currency Code
	CountryCode      EmvTag = "58"
	MerchantName     EmvTag = "59"
	MerchantCity     EmvTag = "60"
	AdditionalInfo   EmvTag = "61"
	Checksum         EmvTag = "63" // CRC
)

func parseEMVCo(data string) map[string]string {
	result := make(map[string]string)

	for i := 0; i < len(data); {
		if i+4 > len(data) {
			break
		}

		// Tag
		tag := data[i : i+2]
		i += 2

		// Length
		length, _ := strconv.Atoi(data[i : i+2])
		i += 2

		// Value
		value := data[i : i+length]
		i += length

		result[tag] = value
	}

	return result
}
