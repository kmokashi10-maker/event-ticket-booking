
## 8. Authorization Rules

### Public Access
- Register
- Login
- View events
- View event details
- Health check

### Authenticated User Access
- Create bookings
- View own bookings
- Cancel own bookings
- Initiate payment

### Admin Access
- Create events
- Update events
- Delete events
- Create ticket types
- Update ticket types
- View all bookings

### Payment Provider Access
- Send payment webhooks.
- Requests must be verified using webhook signatures.

### Security Rules
- Users cannot access other users' bookings.
- Only admins can manage events.
- Users must provide a valid JWT for protected routes.
- Invalid or missing tokens return HTTP 401.
- Insufficient permissions return HTTP 403.
