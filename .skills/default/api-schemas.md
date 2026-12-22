# Rentalot API Schemas

> All OpenAPI component schemas for the Rentalot v1 API.
> Source: https://rentalot.ai/api/v1/openapi.json

## Idempotency retry contract

The OpenAPI info description specifies that the server atomically claims `Idempotency-Key` before executing an operation. Concurrent requests or an unknown outcome return `409` with `Retry-After: 1` and same-key retry or reconciliation guidance. Wait at least one second before retrying the same request with the same key. If the outcome remains unknown, reconcile the original operation through resource or job read-back; do not switch to a new key, which can duplicate the operation. This guidance applies to idempotency conflicts, not every `409`.

This is a description-only contract update; endpoints and request/response schema shapes are unchanged. The CLI preserves server error guidance and retry metadata without automatic retries, and currently has no flag to supply `Idempotency-Key`.

## ID Types

All IDs are `string (uuid)`:
- `PropertyId`, `ContactId`, `ConversationId`, `ShowingId`, `DraftId`, `FollowupId`
- `WorkflowId`, `WorkflowRunId`, `WebhookId`, `JobId`, `SessionId`

---

## Property

The v1 public property response omits internal ownership and lifecycle fields. Existing legacy records may have a null `propertyType`.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string (uuid) | Yes | Unique property identifier |
| title | string | Yes | Human-readable title; omitted create titles are derived from address |
| address | string | Yes | Street address |
| unitNumber | string or null | Yes | Unit/apartment/suite number |
| buildingId | string (uuid) or null | Yes | Read-only account-scoped building grouping apartment/condo units |
| city | string or null | Yes | City name |
| state | string or null | Yes | State/province code |
| zip | string or null | Yes | ZIP/postal code |
| monthlyRent | integer | Yes | Monthly rent in whole dollars |
| bedrooms | integer | Yes | Number of bedrooms; `0` represents a studio |
| propertyType | string or null | Yes | `house`, `apartment`, `condo`, `townhouse`, or `room` |
| bathrooms | number | Yes | Number of bathrooms |
| features | array[string] | Yes | Property features/amenities |
| status | string | Yes | `active`, `rented`, `inactive`, or `archived` |
| availabilityDate | string or null | Yes | ISO 8601 date (YYYY-MM-DD) |
| description | string or null | Yes | Free-text description |
| createdAt | string | Yes | ISO 8601 timestamp |
| updatedAt | string | Yes | ISO 8601 timestamp |

## CreatePropertyRequest

Required: `address`, `monthlyRent`, `bedrooms`, `bathrooms`

| Field | Type | Description |
|-------|------|-------------|
| title | string | Optional human-readable title |
| address | string | Street address |
| unitNumber | string or null | Optional unit number (max 50 characters); null or blank clears; omission lets the server parse a trailing Unit/Apt/Suite/# address suffix |
| city | string | City |
| state | string | State/province |
| zip | string | ZIP/postal code |
| monthlyRent | integer | Monthly rent (whole dollars) |
| bedrooms | integer | Bedrooms; non-negative, including `0` for a studio |
| propertyType | string | `house` / `apartment` / `condo` / `townhouse` / `room` |
| bathrooms | number | Positive bathroom count |
| features | array[string] | Features/amenities |
| availabilityDate | string (date) | Available date |
| status | string | `active` / `rented` / `inactive` / `archived` |
| isPublic | boolean | Public listing visibility; trial writes must remain private |
| description | string | Property description; must not contain phone numbers, email addresses, or website links. Use the listing contact form. |

The general v1 schema accepts canonical `propertyType` values when the server-side property-types feature is enabled. The development-only trial first-job path should omit `propertyType` and keep `isPublic` false; trial eligibility and limits remain server-owned.

## UpdatePropertyRequest

Same canonical fields as `CreatePropertyRequest`, all optional. Send only fields to change. Use `title`, `propertyType`, and `monthlyRent`, never legacy `name`, `type`, or `rent` JSON keys.

Create and update reject descriptions containing contact info with HTTP `400` and a validation message directing users to the listing contact form. The CLI preserves this message without retrying. Contact detection remains server-owned. The offline [OpenAPI contract excerpt](../../cmd/rentalot/testdata/property-description.openapi.json) records this description-field metadata and illustrative validation responses; it is not a full server schema snapshot.

The CLI exposes `unitNumber` as `--unit-number` on create and update. An empty or whitespace-only value sends null; an absent flag omits the field. `buildingId` is response-only and cannot be set.

## Property list filters

The v1 property list endpoint accepts these relevant query filters:

| Query parameter | Type | Description |
|-----------------|------|-------------|
| `propertyType` | repeated string | One or more canonical values: `house`, `apartment`, `condo`, `townhouse`, or `room`. Send repeated singular keys, such as `propertyType=apartment&propertyType=condo`. |
| `bedroomType` | string | The only supported value is `studio`, which matches properties where `bedrooms=0`. |

The CLI exposes these as repeatable `--property-type` and `--bedroom-type studio` flags on `properties list`. Existing legacy records may still return a null `propertyType`; do not infer a type from the bedroom count.

---

## Contact

The v1 public contact response omits `userId`, `deletedAt`, `metadata`, and `notes`.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string (uuid) | Yes | Unique contact identifier |
| name | string | Yes | Full name |
| email | string or null | Yes | Email address when supplied |
| phone | string or null | Yes | Phone number when supplied |
| status | string | Yes | `prospect` / `scheduled` / `applicant` / `renter` / `archived` |
| role | string | Yes | `prospect` / `tenant` / `landlord` / `property_manager` / `vendor` / `other` |
| channelPreference | string or null | Yes | Preferred messaging channel |
| source | string or null | Yes | Acquisition source |
| referralSource | string or null | Yes | External referral |
| language | string | Yes | ISO 639-1 language code |
| createdAt | string | Yes | ISO 8601 |
| updatedAt | string | Yes | ISO 8601 |

## CreateContact

Required: `name` plus at least one of `email` or `phone`.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| name | string | -- | Contact name |
| email | string (email) | -- | Email |
| phone | string | -- | Phone |
| status | string | prospect | `prospect` / `scheduled` / `applicant` / `renter` / `archived` |
| role | string | prospect | `prospect` / `tenant` / `landlord` / `property_manager` / `vendor` / `other` |
| channelPreference | string | -- | Preferred channel |
| source | string | api | Acquisition source |
| referralSource | string | -- | Referral source |
| language | string | en | ISO 639-1 code |

## UpdateContact

All optional: `name`, `email`, `phone`, `status`, `role`, `channelPreference`, `source`, `referralSource`, `language`, `notes`. The CLI's deprecated `--type` flag is translated to the canonical `role` key.

---

## Conversation

| Field | Type | Description |
|-------|------|-------------|
| id | string (uuid) | |
| contactId | string (uuid) | Contact ID |
| channel | string | whatsapp, telegram, sms, gmail |
| status | string | `active` / `archived` |
| lastMessageAt | string | ISO 8601 |
| messageCount | integer | Total messages |
| createdAt | string | ISO 8601 |

## ConversationMessage

| Field | Type | Description |
|-------|------|-------------|
| id | string (uuid) | |
| conversationId | string (uuid) | |
| direction | string | `inbound` / `outbound` |
| content | string | Message text |
| channel | string | Channel |
| sentAt | string | ISO 8601 |

## ConversationSearchResult

| Field | Type | Description |
|-------|------|-------------|
| messageId | string (uuid) | |
| content | string | Message content |
| direction | string | `inbound` / `outbound` |
| channel | string | |
| sentAt | string | ISO 8601 |
| conversationId | string (uuid) | |
| contactName | string | Contact name |

---

## Showing

| Field | Type | Description |
|-------|------|-------------|
| id | string (uuid) | |
| propertyId | string (uuid) | Property |
| contactId | string (uuid) | Contact |
| title | string | Showing title |
| description | string | Details |
| startTime | string | ISO 8601 |
| endTime | string | ISO 8601 |
| timeZone | string | IANA timezone |
| location | string | Address |
| status | string | `pending` / `confirmed` / `completed` / `cancelled` |
| notes | string | Internal notes |
| source | string | Creation source |
| type | string | `showing` |
| createdAt | string | ISO 8601 |
| updatedAt | string | ISO 8601 |

## CreateShowing

Required: `propertyId`, `contactId`, `title`, `startTime`, `endTime`

Optional: `description`, `timeZone`, `location`, `notes`

## UpdateShowing

All optional: `title`, `description`, `startTime`, `endTime`, `timeZone`, `location`, `status` (`pending`/`confirmed`/`cancelled`/`completed`), `notes`

## AvailabilitySlot

| Field | Type | Description |
|-------|------|-------------|
| date | string | YYYY-MM-DD |
| start | string | ISO 8601 |
| end | string | ISO 8601 |

---

## Event

| Field | Type | Description |
|-------|------|-------------|
| id | string (uuid) | |
| propertyId | string (uuid) | |
| contactId | string (uuid) | |
| title | string | |
| description | string | |
| startTime | string | ISO 8601 |
| endTime | string | ISO 8601 |
| timeZone | string | IANA |
| location | string | |
| status | string | `pending` / `confirmed` / `completed` / `cancelled` |
| notes | string | |
| type | string | `showing` / `call` / `inspection` / `meeting` |
| source | string | `internal` / `google_calendar` / `calcom` |
| createdAt | string | ISO 8601 |
| updatedAt | string | ISO 8601 |

---

## SendMessage

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| contactId | string (uuid) | Yes | |
| body | string | Yes | Message text |
| channel | string | No | `sms` / `whatsapp` / `email` / `gmail` / `telegram` |

## SentMessage

| Field | Type | Description |
|-------|------|-------------|
| id | string (uuid) | |
| content | string | Message body |
| channel | string | `sms` / `whatsapp` / `email` / `gmail` / `telegram` |
| direction | string | `outbound` |
| sentAt | string | ISO 8601 |

---

## Draft

| Field | Type | Description |
|-------|------|-------------|
| id | string (uuid) | |
| contactId | string (uuid) | Target contact |
| propertyId | string (uuid) | Optional property context |
| content | string | Draft body |
| channel | string | `sms` / `whatsapp` / `email` / `gmail` / `telegram` |
| status | string | `pending` / `sent` / `expired` |
| deliveryState | string or null | `sending`, or `unknown`: it may already have been delivered, so do not send it again; the owner settles it in Approvals |
| expiresAt | string | ISO 8601 (24h after creation) |
| createdAt | string | ISO 8601 |
| updatedAt | string | ISO 8601 |

## CreateDraft

Required: `contactId`, `channel`, `body`

Optional: `recipientPhone`, `recipientEmail`

## UpdateDraft

Optional: `body`, `channel`, `recipientPhone`, `recipientEmail`

---

## Followup

| Field | Type | Description |
|-------|------|-------------|
| id | string (uuid) | |
| contactId | string (uuid) | |
| conversationId | string (uuid) | |
| message | string | Follow-up content |
| scheduledFor | string | ISO 8601 |
| status | string | `pending` / `processing` / `sent` / `cancelled` / `failed` |
| createdAt | string | ISO 8601 |

## CreateFollowup

Required: `contactId`, `conversationId`, `scheduledAt`

Optional: `sequenceStep` (integer)

---

## WorkflowTemplate (List)

Availability is server-owned: production v1 workflow, run, and session lists omit development-only lead qualification and its associated records. Gated detail reads return `404 Not Found`, and triggering lead qualification is gated. The OpenAPI shapes below are unchanged by this gate; their presence does not guarantee production availability. Empty filtered lists are valid responses. Treat gated `404` responses as terminal errors rather than successful resources or a reason to poll.

| Field | Type | Description |
|-------|------|-------------|
| id | string (uuid) | |
| name | string | Display name |
| slug | string | URL-safe slug |
| description | string | Description |
| isActive | boolean | Accepts new runs |
| isPublic | boolean | Public chat access |
| createdAt | string | ISO 8601 |

## WorkflowTemplateFull (Detail)

Extends WorkflowTemplate with:

| Field | Type | Description |
|-------|------|-------------|
| steps | array[object] | Ordered step definitions |
| triggerType | string | `manual` / `deep_link` / `automatic` / `scheduled` |
| triggerConfig | object | Trigger-specific config |
| exitConditions | object | `{ maxMessages, timeoutDays }` |
| questionConfig | object | OQAAT form config |
| completionConfig | object | Completion screen config |
| introMessage | string | Opening message |
| voiceConfig | object | Voice agent config |
| currentVersion | number | Template version |
| updatedAt | string | ISO 8601 |

### Step Types

| Type | Description |
|------|-------------|
| send_message | Send a message (supports `{contact.name}` interpolation) |
| wait | Pause for a duration (e.g. `30s`, `24h`) |
| wait_for_reply | Ask a question and wait |
| condition | Branch based on condition (yes/no) |
| ask_choice | Multiple-choice options |
| switch | Route based on context value |
| update_contact | Update contact fields |
| notify_agent | Store notification summary |
| agent | AI-powered conversation step |
| property_match | Search listings and recommend |
| end | End workflow and email details |

## CreateWorkflowTemplate

Required: `name`, `steps`, `triggerType`

Optional: `description`, `triggerConfig`, `exitConditions`, `questionConfig`, `completionConfig`, `isPublic`, `introMessage`, `voiceConfig`, `isActive`

## UpdateWorkflowTemplate

All fields from Create, all optional. Version auto-increments on execution field changes.

## WorkflowRun

| Field | Type | Description |
|-------|------|-------------|
| id | string (uuid) | |
| templateId | string (uuid) | Source template |
| contactId | string (uuid) | |
| propertyId | string (uuid) | Optional property context |
| status | string | `pending` / `running` / `paused` / `completed` / `cancelled` / `failed` |
| currentStepIndex | number | Zero-based step index |
| messagesSent | number | Total messages sent |
| exitReason | string | Why run ended (null if active) |
| startedAt | string | ISO 8601 |
| completedAt | string | ISO 8601 (null if active) |

## TriggerWorkflow

Required: `workflowId`, `contactId`

Optional: `propertyId`

---

## WebhookSubscription

| Field | Type | Description |
|-------|------|-------------|
| id | string (uuid) | |
| url | string (uri) | HTTPS endpoint |
| events | array[string] | Subscribed event types |
| active | boolean | Delivering events |
| description | string | Label |
| lastDeliveredAt | string | ISO 8601 |
| lastFailedAt | string | ISO 8601 |
| createdAt | string | ISO 8601 |
| updatedAt | string | ISO 8601 |

## CreateWebhook

Required: `url` (HTTPS), `events`

Optional: `description`

## UpdateWebhook

All optional: `url`, `events`, `active`, `description`

---

## PropertyImage

| Field | Type | Description |
|-------|------|-------------|
| id | string (uuid) | |
| url | string (uri) | CDN URL (Cloudflare Image Transformations) |
| altText | string | Alt text |
| order | integer | Display order (0-indexed) |

## V1PresignImageRequest

Required: `fileName`, `contentType` (`image/jpeg`/`image/png`/`image/webp`), `sizeBytes` (max 10MB)

## V1ConfirmImageRequest

Required: `r2Key`, `contentType` (`image/jpeg`/`image/png`/`image/webp`), `sizeBytes` (max 10MB)

Optional: `altText`

## V1PresignImageBatchRequest

`{ "images": [{ "fileName", "contentType", "sizeBytes" }] }` (max 20)

## V1ConfirmImageBatchRequest

`{ "images": [{ "r2Key", "contentType", "sizeBytes", "altText?" }] }`

Presign and confirm (including batches) no longer accept `image/heic`. Convert HEIC files to JPEG, PNG, or WebP before uploading.

Confirm and confirm-batch inspect the uploaded bytes for a real JPEG, PNG, or WebP image and screen for NSFW content. Rejected images return HTTP `422`; the server deletes the rejected upload. Preserve the server's error detail and start a new presign/upload with a suitable replacement image instead of confirming the deleted key again. Do not assume other batch images were confirmed after a failed batch.

CLI commands are under `rentalot properties images`: `presign`, `confirm`, `presign-batch`, and `confirm-batch`. Single requests use `--content-type` and `--size-bytes`, with `--file-name` for presign or `--r2-key` and optional `--alt-text` for confirm. Batch requests read the corresponding `{"images": [...]}` object with `--file`. These commands send metadata; callers upload bytes to the returned presigned URL separately.

## ImportImagesRequest

`{ "urls": ["https://..."] }`

## BulkCreatePropertiesRequest

`{ "properties": [{ ...flexible field names... }] }` (max 500)

---

## Session

| Field | Type | Description |
|-------|------|-------------|
| id | string (uuid) | |
| contactId | string (uuid) | |
| workflowTemplateId | string (uuid) | |
| submission | object | Key-value pairs from form |
| status | string | `active` / `completed` / `expired` / `draft` |
| reviewStatus | string | `pending_review` / `approved` / `denied` |
| reviewNotes | string | Internal notes |
| reviewedAt | string | ISO 8601 |
| createdAt | string | ISO 8601 |
| updatedAt | string | ISO 8601 |
| expiresAt | string | ISO 8601 |

## ReviewSession

Required: `reviewStatus` (`approved` / `denied`)

Optional: `reviewNotes` (max 2000 chars)

---

## AgentSettings

| Field | Type | Description |
|-------|------|-------------|
| agentName | string | AI agent display name |
| businessName | string or null | Optional business name, max 100 characters; an empty string clears it |
| customInstructions | string | Custom system prompt |
| timezone | string | IANA timezone |
| workingHours | WorkingHours | `{ start, end, days }` |
| defaultShowingDuration | number | 30, 45, or 60 minutes |
| emailSignOff | string | Email signature |
| publicChatIntro | string | Public chat welcome |
| prescreeningEnabled | boolean | |
| profilePublic | boolean | |
| licenseNumber | string | RE license |
| publicPhone | string | Public phone |
| followupEnabled | boolean | |
| followupIdleHours | number | 24, 48, or 72 |
| followupMaxSteps | number | 1-3 |
| voiceEnabled | boolean | |
| voicePromptAddition | string | Voice prompt extra |
| voiceFirstMessage | string | Voice greeting |
| allowInternationalPhone | boolean | |
| bookingUrl | string | External booking URL |
| externalLinkUrl | string | |
| externalLinkLabel | string | |
| showExternalLinkOnProfile | boolean | |
| showExternalLinkOnCompletion | boolean | |
| callHumanEnabled | boolean | |
| followupTemplates | array[object] | `[{ step: 1, template: "..." }]` — placeholders: `{contactName}`, `{agentName}`, `{propertyAddress}` |
| emailPreferences | EmailPreferences | |

`GET /api/v1/settings` may return `businessName` as a string or null. In
`PATCH /api/v1/settings`, `businessName` is optional and nullable; omit it to
leave the name unchanged, or send an empty string to clear it. The CLI exposes
this field as `settings update --business-name "Cedar Rentals"`; use
`--business-name ""` to clear it. JSON output preserves null responses.

## WorkingHours

| Field | Type | Description |
|-------|------|-------------|
| start | string | HH:mm (24h) |
| end | string | HH:mm (24h) |
| days | array[number] | ISO weekdays (1=Mon, 7=Sun) |

## EmailPreferences

| Field | Type | Description |
|-------|------|-------------|
| marketing | boolean | Marketing emails |
| applicationNotifications | boolean | Application notifications |
| notifyProspectOnReview | boolean | Email prospect on review |
| emailProspectMatches | boolean | Email matching properties |
| schedulingEmailEnabled | boolean | Scheduling confirmations |
| dailyLeasingBriefEnabled | boolean | Daily leasing brief emails |
| dailyLeasingBriefNoActivityEnabled | boolean | Daily leasing brief emails when there is no activity |

The CLI exposes the daily brief preferences through
`settings update --daily-leasing-brief-enabled=true` and
`settings update --daily-leasing-brief-no-activity-enabled=false`.
Only supplied preferences are sent in `emailPreferences`; `=false` explicitly
disables a preference.

## FollowupSettings

| Field | Type | Description |
|-------|------|-------------|
| enabled | boolean | Auto follow-ups on/off |
| idleHours | number | Hours before follow-up |
| maxSteps | number | Max sequence steps |

## ErrorResponse

```json
{
  "error": {
    "code": "string",
    "message": "string",
    "details": [{ "field": "string", "message": "string" }]
  }
}
```
