# Frontend Application Specification: Sports Betting Platform

This document contains all the necessary context, business logic, endpoints, and data models to build the frontend application for the `go-betting-app` backend.

## 1. Overview
The platform is a **real-money sports betting application** focused on football (similar to Bet365 or FanDuel). Users can register, deposit money into a wallet, browse upcoming and live matches, view odds, place bets (singles or accumulators), and receive payouts when bets win.

The backend consists of four strictly segregated microservices (Identity, Wallet, Odds, Betting) communicating via gRPC and Kafka. The frontend communicates with the backend via **REST APIs** exposed through a gRPC-Gateway.

All monetary values are stored and transmitted as **cents** (e.g., ₹100.50 is represented as `10050`). Amounts should be formatted as decimal values in the UI by dividing by 100.

## 2. Authentication
- **Method**: JWT (Access Token & Refresh Token).
- The `access_token` should be passed in the `Authorization` header as a Bearer token (`Authorization: Bearer <token>`) for all authenticated endpoints.
- Unauthenticated endpoints include `/v1/identity/register`, `/v1/identity/login`, `/v1/odds/events` (browsing matches is public).

## 3. Core Business Flows

### User Onboarding & Auth
1. **Registration**: User provides email, mobile, password, name, DOB, country, currency.
2. **Login**: User logs in with email and password, receiving JWT tokens.

### Browsing Matches
1. Users view a list of football matches (`/v1/odds/events`), filterable by status (Upcoming, Live) or competition.
2. Clicking a match loads its markets and selections (`/v1/odds/events/{event_id}/markets`), showing the betting options (e.g., Match Winner 1X2, Over/Under 2.5) and current odds.

### Betting Flow
1. User clicks on odds to add a `Selection` to their "Bet Slip".
2. User enters a stake amount (in cents). Potential payout is calculated (`stake * decimal_odds`).
3. User confirms the bet. The client MUST generate an `idempotency_key` (UUID) to prevent double-charging on retries.
4. Betting API is called. A successful response means the wallet was debited and the bet is placed.

### Wallet & Payouts
1. **Deposit/Withdrawal**: Interacts with the wallet service.
2. **Settlement**: Handled asynchronously by the backend using Kafka. When a match finishes, bets are settled automatically, and winning amounts are credited to the user's wallet. The frontend should poll or refresh balance/bet history to reflect these changes.

---

## 4. REST API Endpoints

*Note: All request/response bodies are in JSON. Enums are usually mapped to strings or their integer values in standard proto-to-JSON mappings.*

### A. Identity Service

- **POST `/v1/identity/register`**
  - **Body**: `{ "email": "", "mobile": "", "password": "", "full_name": "", "dob": "YYYY-MM-DD", "country": "", "currency": "" }`
  - **Response**: `{ "user": {UserObject}, "access_token": "...", "refresh_token": "..." }`

- **POST `/v1/identity/login`**
  - **Body**: `{ "email": "", "password": "" }`
  - **Response**: `{ "user": {UserObject}, "access_token": "...", "refresh_token": "..." }`

- **POST `/v1/identity/validate`**
  - **Body**: `{ "access_token": "..." }`
  - **Response**: `{ "valid": true, "user_id": "...", "email": "..." }`

- **GET `/v1/identity/users/{user_id}`**
  - **Response**: `{ "user": {UserObject} }`

### B. Wallet Service

- **GET `/v1/wallet/balance/{user_id}`**
  - **Response**: `{ "wallet": {WalletObject} }`

- **POST `/v1/wallet/reserve`** / **POST `/v1/wallet/debit`** / **POST `/v1/wallet/credit`**
  - **Body**: `{ "user_id": "", "amount_cents": 1000, "reference_id": "", "reference_type": "REFERENCE_TYPE_..." (enum), "description": "" }`
  - **Response**: `{ "success": true, "transaction": {TransactionObject} }`

### C. Odds Service

- **GET `/v1/odds/events`**
  - **Query Params**: `status`, `competition`, `page_size`, `page_token`
  - **Response**: `{ "events": [{EventObject}, ...], "next_page_token": "..." }`

- **GET `/v1/odds/events/{event_id}/markets`**
  - **Response**: `{ "markets": [{MarketObject}, ...] }`

- **GET `/v1/odds/selections/{selection_id}`**
  - **Response**: `{ "selection": {SelectionObject} }`

### D. Betting Service

- **POST `/v1/betting/place`**
  - **Body**: 
    ```json
    {
      "user_id": "...",
      "bet_type": "BET_TYPE_SINGLE", // or BET_TYPE_ACCUMULATOR
      "total_stake_cents": 50000,
      "idempotency_key": "uuid-...",
      "legs": [
        { "selection_id": "...", "event_id": "...", "market_type": "1X2", "stake_cents": 50000 }
      ]
    }
    ```
  - **Response**: `{ "bet_slip": {BetSlipObject} }`

- **GET `/v1/betting/bets/{slip_id}`**
  - **Response**: `{ "bet_slip": {BetSlipObject} }`

- **GET `/v1/betting/history/{user_id}`**
  - **Query Params**: `status`, `page_size`, `page_token`
  - **Response**: `{ "bet_slips": [{BetSlipObject}, ...], "next_page_token": "..." }`

---

## 5. Data Models

### UserObject
```json
{
  "user_id": "str", "email": "str", "mobile": "str", "full_name": "str", 
  "dob": "str", "country": "str", "currency": "str", 
  "kyc_status": "KYC_STATUS_...", "is_verified": bool, "created_at": "timestamp"
}
```
*KYC_STATUS Enums: UNSPECIFIED, PENDING, VERIFIED, REJECTED*

### WalletObject
```json
{
  "wallet_id": "str", "user_id": "str", "currency": "str",
  "real_balance_cents": int64, "bonus_balance_cents": int64, "version": int32
}
```

### EventObject (Football Match)
```json
{
  "event_id": "str", "home_team": "str", "away_team": "str", "competition": "str",
  "kick_off_time": "timestamp", "status": "EVENT_STATUS_...", 
  "home_score": int32, "away_score": int32
}
```
*EVENT_STATUS Enums: UNSPECIFIED, UPCOMING, LIVE, FINISHED*

### MarketObject & SelectionObject
```json
{
  "market_id": "str", "event_id": "str", "market_type": "str", 
  "status": "MARKET_STATUS_...", "suspend_reason": "str",
  "selections": [
    {
      "selection_id": "str", "market_id": "str", "name": "str", 
      "odds_decimal": "str", "odds_updated_at": "timestamp"
    }
  ]
}
```
*MARKET_STATUS Enums: UNSPECIFIED, OPEN, SUSPENDED, CLOSED*

### BetSlipObject & BetLegObject
```json
{
  "slip_id": "str", "user_id": "str", "bet_type": "BET_TYPE_...", 
  "total_stake_cents": int64, "potential_payout_cents": int64, 
  "status": "BET_STATUS_...",
  "legs": [
    {
      "leg_id": "str", "slip_id": "str", "selection_id": "str", "event_id": "str",
      "market_type": "str", "selection_name": "str", "odds_at_placement": "str",
      "stake_cents": int64, "result": "LEG_RESULT_..."
    }
  ],
  "created_at": "timestamp", "settled_at": "timestamp"
}
```
*BET_TYPE Enums: UNSPECIFIED, SINGLE, ACCUMULATOR*
*BET_STATUS Enums: UNSPECIFIED, PENDING, ACTIVE, WON, LOST, VOID, CASHED_OUT*
*LEG_RESULT Enums: UNSPECIFIED, PENDING, WON, LOST, VOID*
