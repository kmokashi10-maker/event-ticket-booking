
# Event Ticket Booking API - Database Schema

Database: MySQL

## 1. Users Table

Stores registered users and admins.

| Column | Data Type | Description |
|---|---|---|
| id | BIGINT | Primary Key |
| name | VARCHAR(100) | User name |
| email | VARCHAR(255) | Unique email |
| password_hash | VARCHAR(255) | Hashed password |
| role | VARCHAR(20) | user or admin |
| created_at | TIMESTAMP | Account creation time |

## 2. Events Table

Stores event information.

| Column | Data Type | Description |
|---|---|---|
| id | BIGINT | Primary Key |
| admin_id | BIGINT | Foreign Key referencing users |
| title | VARCHAR(255) | Event title |
| description | TEXT | Event description |
| city | VARCHAR(100) | Event city |
| venue | VARCHAR(255) | Event venue |
| event_date | DATETIME | Event date and time |
| created_at | TIMESTAMP | Creation time |

## 3. Ticket Types Table

Stores ticket categories and availability.

| Column | Data Type | Description |
|---|---|---|
| id | BIGINT | Primary Key |
| event_id | BIGINT | Foreign Key referencing events |
| name | VARCHAR(100) | VIP, Regular, etc. |
| price | DECIMAL(10,2) | Ticket price |
| total_quantity | INT | Total tickets |
| available_quantity | INT | Remaining tickets |

## 4. Bookings Table

Stores ticket booking information.

| Column | Data Type | Description |
|---|---|---|
| id | BIGINT | Primary Key |
| user_id | BIGINT | Foreign Key referencing users |
| ticket_type_id | BIGINT | Foreign Key referencing ticket_types |
| quantity | INT | Number of tickets |
| status | VARCHAR(30) | pending, confirmed, expired, cancelled |
| idempotency_key | VARCHAR(255) | Prevents duplicate requests |
| created_at | TIMESTAMP | Booking creation time |

## 5. Payments Table

Stores payment information.

| Column | Data Type | Description |
|---|---|---|
| id | BIGINT | Primary Key |
| booking_id | BIGINT | Foreign Key referencing bookings |
| amount | DECIMAL(10,2) | Payment amount |
| status | VARCHAR(30) | pending, success, failed |
| transaction_id | VARCHAR(255) | Payment provider transaction ID |
| created_at | TIMESTAMP | Payment creation time |

## Relationships

- One user can have many bookings.
- One admin can create many events.
- One event can have many ticket types.
- One ticket type can have many bookings.
- One booking can have multiple payment attempts.
