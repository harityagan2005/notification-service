# notification-service

Dispatches high-volume push notifications, transactional emails, and SMS alerts

---

- **Framework:** GOLANG
- **Database:** REDIS
- **Owner:** Platform Team
- **Managed by:** DevForge IDP

## Local Development

Run with Docker:
```bash
docker build -t notification-service:local .
docker run -p 8080:8080 notification-service:local
```
