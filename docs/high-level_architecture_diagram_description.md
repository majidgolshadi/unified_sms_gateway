## High-Level Architecture Diagram Description

### Unified SMS Orchestration Platform (USOP)

This section describes the high-level architecture of the Unified SMS Orchestration Platform and how its components interact. The diagram should be visualized as a multi-layer architecture with external systems on the left/right and the platform services in the center.

---

# 1. Architecture Overview (Diagram Narrative)

The USOP platform sits between **Customer Applications** (websites, mobile apps, enterprise backends) and multiple **SMS Providers** (X, Y, Z, W). Customers integrate only once with USOP through a unified API gateway. USOP internally selects the most appropriate SMS provider based on configurable routing rules, provider health, and customer provider credit thresholds.

The architecture is designed as a **multi-tenant SaaS platform**, where each customer has isolated configuration, provider credentials, and routing policies.

---

# 2. High-Level Architecture Layers

## 2.1 External Layer (Clients)

### Customer Applications

* Websites
* Mobile applications
* Backend systems
* CRM systems
* ERP systems

**Interaction Method:**
Customers call USOP using REST APIs (or optionally gRPC later).

**Key API Requests:**

* Send Single SMS
* Send Batch SMS
* Query Delivery Status

---

## 2.2 Edge Layer (Platform Entry Point)

### API Gateway / Load Balancer

This is the single entry point into the platform.

**Responsibilities:**

* Routing incoming traffic to internal services
* Rate limiting per customer
* API authentication (API key / OAuth token)
* Request validation
* Idempotency enforcement
* Logging request metadata
* Multi-tenant request context resolution

---

## 2.3 Core Application Layer (Business Services)

### 2.3.1 Authentication & Tenant Management Service

Manages:

* Customer registration and login
* Tenant configuration
* API key issuance
* Access control

This service ensures every request is mapped to the correct tenant/customer.

---

### 2.3.2 SMS Orchestration Service (Core Engine)

This is the central service responsible for executing SMS operations.

**Responsibilities:**

* Accept SMS send requests
* Normalize input into an internal message format
* Request routing decisions from the Routing Engine
* Call Provider Adapter Layer to send messages
* Store transaction logs
* Return unified message IDs to customers

This service is stateless and horizontally scalable.

---

### 2.3.3 Routing & Policy Engine

This service determines the best SMS provider to use per message.

**Inputs:**

* Customer provider priority order
* Customer routing rules (country, number range, domestic/international)
* Provider health status
* Provider credit status
* Customer failover preferences

**Outputs:**

* Selected provider (X/Y/Z/W)
* Fallback provider list (priority-based)

This engine ensures deterministic provider selection.

---

### 2.3.4 Provider Adapter Layer (Provider Integration Framework)

This layer contains adapter modules for each SMS provider.

Example modules:

* Provider X Adapter
* Provider Y Adapter
* Provider Z Adapter
* Provider W Adapter

**Responsibilities:**

* Translate internal SMS request format into provider-specific API format
* Apply correct authentication per tenant-provider
* Handle provider response normalization
* Implement retry logic per provider
* Convert provider delivery statuses into a unified status model

This layer isolates provider differences and enables plug-and-play provider onboarding.

---

### 2.3.5 Delivery Tracking Service

Handles:

* Polling providers for delivery status
* Processing provider callbacks/webhooks (if supported)
* Updating message delivery state in database
* Serving delivery status queries to customers

This service provides a unified delivery status API.

---

### 2.3.6 Credit & Budget Monitoring Service

This service continuously monitors provider credit/balance for each tenant.

**Responsibilities:**

* Call provider credit APIs (if available)
* Track remaining balance per provider per customer
* Compare against customer-defined thresholds
* Mark provider as "low credit" or "unavailable due to credit"
* Trigger notifications when threshold is reached

---

### 2.3.7 Provider Health Monitoring Service

Monitors provider availability and stability.

**Responsibilities:**

* Periodic health checks (ping/health API)
* Incident detection and provider status updates
* Track degraded/unhealthy providers
* Expose provider health status to Routing Engine

---

### 2.3.8 Notification Service

Sends alerts to customers via configured channels.

**Notification triggers:**

* Credit threshold reached
* Provider incident detected
* No healthy provider available
* Queue overflow or dropping started

**Channels:**

* Email
* Webhook callback
* SMS (optional)

---

### 2.3.9 Queueing & Retry Service (Optional but Recommended)

This service is activated when customers choose "queue" mode.

**Responsibilities:**

* Queue SMS requests when no provider is available
* Retry sending when provider becomes healthy or has sufficient credit
* Support retry backoff policy
* Support TTL expiration and dead-letter queue

Technologies can include Kafka, RabbitMQ, Redis Streams, or SQS.

---

## 2.4 Data Layer (Storage)

### 2.4.1 Primary Database (Relational)

Stores:

* Customer accounts and tenant profiles
* Provider credentials (encrypted)
* Routing rules and priorities
* Message logs and metadata
* Delivery status history
* Credit thresholds configuration
* Audit logs

Recommended: PostgreSQL.

---

### 2.4.2 Cache Layer (Low Latency)

Stores:

* Provider health status
* Provider credit snapshots
* Routing rules hot cache
* Tenant configuration cache

Recommended: Redis.

---

### 2.4.3 Message Queue / Event Bus

Used for:

* Batch SMS processing
* Delivery status updates
* Retry workflows
* Notification dispatching
* Provider health check results

Recommended: Kafka / RabbitMQ / SQS.

---

## 2.5 Observability Layer (Cross-Cutting)

### Monitoring & Metrics

* Provider success rate
* Latency per provider
* Failover count
* SMS delivery success ratio
* Queue depth
* Credit threshold events

### Logging

* API request logs
* Provider response logs (masked)
* Error logs and incidents
* Audit trails

### Tracing

* End-to-end message trace IDs across services

---

# 3. External Integrations Layer (Right Side of Diagram)

## 3.1 SMS Providers (X, Y, Z, W)

Each provider supports at minimum:

* Health Check API
* Send Single SMS API
* Send Batch SMS API
* Delivery Status API

The Provider Adapter Layer communicates directly with these provider APIs.

---

# 4. End-to-End Request Flow (Diagram Sequence)

## 4.1 Send SMS (Single)

1. Customer Application sends request to USOP Unified API.
2. API Gateway authenticates request and forwards it.
3. SMS Orchestration Service normalizes message format.
4. Routing Engine selects best provider based on:

   * routing rules
   * provider priority
   * provider health
   * credit availability
5. Provider Adapter sends SMS to selected provider.
6. Response is normalized and returned with unified message ID.
7. Message metadata stored in database.
8. Delivery Tracking Service updates status asynchronously.

---

## 4.2 Failover Scenario (Provider Incident)

1. Provider Health Monitoring detects provider X is unhealthy.
2. Provider X marked unavailable in cache/database.
3. Routing Engine automatically avoids provider X.
4. Next SMS request is routed to provider Z.
5. No changes required from customer.

---

## 4.3 Failover Scenario (Credit Exhausted)

1. Credit Monitoring detects provider X credit below threshold.
2. Notification Service alerts customer.
3. Provider X marked "low credit" or "disabled".
4. Routing Engine routes messages to provider Z automatically.

---

## 4.4 No Provider Available

1. Routing Engine detects no healthy provider with credit.
2. Depending on customer preference:

   * Drop request and return error immediately
   * Queue request for later retry
3. Notification Service alerts customer of the issue.

---

# 5. Diagram Components Summary (What Should Appear in the Diagram)

### Left Side

* Customer Applications

### Middle (USOP Platform Box)

* API Gateway
* Authentication/Tenant Service
* SMS Orchestration Service
* Routing & Policy Engine
* Provider Adapter Layer
* Delivery Tracking Service
* Credit Monitoring Service
* Health Monitoring Service
* Notification Service
* Queue/Retry Service

### Bottom (Data Stores)

* MySQL (main DB)
* Redis (cache)
* SNS/SQS (event bus)

### Right Side

* SMS Provider X
* SMS Provider Y
* SMS Provider Z
* SMS Provider W

---

# 6. Key Architecture Principles Reflected in the Diagram

* **Multi-Tenant SaaS Design**
* **Provider Abstraction via Adapter Pattern**
* **High Availability via automatic failover**
* **Event-driven design for retries, delivery tracking, and notifications**
* **Centralized policy-driven routing**
* **Security-first approach for provider credentials**
* **Observability-first approach for operational monitoring**

---

# 7. Optional Diagram Enhancements (Recommended)

To make the architecture diagram more complete, it is recommended to include:

* A "Secrets Vault" component (AWS Secrets Manager / Hashicorp Vault)
* A "Webhook Receiver" component for delivery callbacks
* A "Dashboard UI" for customer configuration
* A "Dead Letter Queue" for failed queued messages
* A "Fraud/Abuse Prevention Module" (rate limiting, anomaly detection)

---

