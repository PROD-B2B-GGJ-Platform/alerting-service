# Alerting Service

Intelligent alerting service with Alertmanager, Slack, Email, and PagerDuty integration.

## Version
10.0.0.1

## Technology Stack
- Go 1.21
- Prometheus Alertmanager
- Slack/Email/PagerDuty

## Features

### Implemented (MVP)
- ✅ Alert management API
- ✅ Alert silencing
- ✅ Alert rules management
- ✅ Multi-channel notifications (Slack, Email, PagerDuty)

### Not Implemented
- ❌ Alertmanager integration (using mocks)
- ❌ Alert grouping/deduplication
- ❌ Alert escalation policies
- ❌ On-call rotation management
- ❌ Alert history and analytics

## API Endpoints

### Get Alerts
```http
GET /api/v1/alerts
```

### Create Alert
```http
POST /api/v1/alerts
```

### Silence Alert
```http
POST /api/v1/alerts/{id}/silence
```

### Get Rules
```http
GET /api/v1/rules
```

### Create Rule
```http
POST /api/v1/rules
```

## Port
8103

## License
Proprietary - GoGrabJob B2B Platform

