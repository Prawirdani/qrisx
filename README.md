# qrisx

**qrisx** is a Go library for working with **QRIS** (Quick Response Code Indonesian Standard).
It helps developers parse, inspect, and generate QRIS payloads with a focus on supporting both **static** and **dynamic** QR use cases.

---

## 🚀 What is QRIS?

QRIS is the Indonesian national QR code standard mandated by **Bank Indonesia**.
It’s based on the **EMVCo QR specification**, which ensures that QR payments are interoperable across all banks and e-wallets in Indonesia.

With QRIS:

* Merchants can accept payments from any supporting bank or wallet.
* Customers can pay using just one QR code, regardless of their payment provider.
* PSPs (Payment Service Providers) and BI (Bank Indonesia) work together to enable a unified ecosystem.

---

## ✨ What qrisx aims to do

* **Parse** QRIS payloads into structured fields.
* **Convert** between **static** (customer enters amount) and **dynamic** (QR includes amount).
* **Inspect** merchant information (PSP, merchant ID, merchant name, category, etc.).
* **Generate** valid QRIS strings that pass CRC validation.

---

## 🛠️ Status

This project is in **early development**.
The first goal is to build a **reliable QRIS parser and generator** that can be used as the foundation for payment integrations or QRIS utilities.

---

## 📚 Planned Features

* Parse QRIS TLV structure into Go structs.
* Extract merchant account info (PSP ID, merchant ID, merchant type).
* Support static → dynamic QRIS conversion with transaction amount.
* Validate and recalculate CRC checksums.
* Provide helper methods for merchant/category lookups.

---

## 💡 Example Use Cases

* Fintech apps that want to scan and interpret QRIS codes.
* Merchants that need to generate dynamic QRIS on the fly (e.g., POS systems).
* Payment gateways that want to unify QR parsing logic.
* Developers experimenting with Indonesia’s payment ecosystem.

---

## 📌 Roadmap (Early Phase)

1. Basic parser & TLV utilities.
2. QRIS payload inspection.
3. Static → dynamic conversion.
4. QR generation utilities.
5. Integration with Go QR code libraries.

---
