# Thermal Printing Service

บริการ Microservice สำหรับสั่งพิมพ์ผ่านเครื่องพิมพ์ Thermal (ESC/POS) ผ่าน HTTP API

## คุณสมบัติ
- รองรับการเชื่อมต่อผ่าน Network (TCP/IP) และ CUPS
- จัดการคำสั่งพิมพ์ด้วย JSON payload
- รองรับการพิมพ์ข้อความ (Text), QR Code, การป้อนกระดาษ (Feed), การตัดกระดาษ (Cut) และการจัดวาง (Alignment)

## การติดตั้งและใช้งาน

### 1. การตั้งค่า (Configuration)
แก้ไขไฟล์ `config.yaml` เพื่อตั้งค่าการเชื่อมต่อ:

```yaml
server:
  port: 8080 # พอร์ตที่ Service จะทำงาน
printer:
  type: network # ประเภทเครื่องพิมพ์: network หรือ cups
  address: "192.168.123.100:9100" # IP:Port สำหรับ network หรือชื่อเครื่องพิมพ์สำหรับ cups
```

### 2. การรัน Service
ใช้คำสั่ง Go เพื่อรัน Service:

```bash
go run main.go
```

## API Reference

### 1. สั่งพิมพ์ (Print)
- **Endpoint:** `POST /v1/print`
- **Content-Type:** `application/json`

#### โครงสร้าง Payload
Payload จะต้องส่งเป็นรายการคำสั่ง (`commands`) ดังนี้:

```json
{
  "commands": [
    {
      "type": "align",
      "align": "center"
    },
    {
      "type": "text",
      "content": "สวัสดี CentAccess",
      "bold": true
    },
    {
      "type": "qr",
      "content": "https://centaccess.com",
      "align": "center"
    },
    {
      "type": "feed",
      "lines": 3
    },
    {
      "type": "cut"
    }
  ]
}
```

#### รายละเอียดคำสั่ง (Command Types)

| คำสั่ง (Type) | พารามิเตอร์ | คำอธิบาย |
| :--- | :--- | :--- |
| `text` | `content`, `bold`, `underline`, `align` | พิมพ์ข้อความ |
| `qr` | `content`, `align` | พิมพ์ QR Code |
| `feed` | `lines` | ป้อนกระดาษตามจำนวนบรรทัดที่ระบุ |
| `align` | `align` (left, center, right) | ตั้งค่าการจัดวางข้อความ/รูปภาพ |
| `cut` | - | ตัดกระดาษ |

### 2. ตรวจสอบสถานะ (Health Check)
- **Endpoint:** `GET /v1/health`
- **Response:** `{"status": "UP"}`

## ตัวอย่างการส่งคำสั่งด้วย cURL

```bash
curl -X POST http://localhost:8080/v1/print \
     -H "Content-Type: application/json" \
     -d '{
       "commands": [
         {"type": "align", "align": "center"},
         {"type": "text", "content": "CentAccess", "bold": true},
         {"type": "text", "content": "Thermal Printer Service"},
         {"type": "feed", "lines": 1},
         {"type": "qr", "content": "https://centaccess.com"},
         {"type": "feed", "lines": 5},
         {"type": "cut"}
       ]
     }'
```

---
พัฒนาโดยทีมงาน CentAccess
