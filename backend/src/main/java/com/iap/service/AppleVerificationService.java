package com.iap.service;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import okhttp3.*;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;

import java.io.IOException;
import java.time.Instant;
import java.time.LocalDateTime;
import java.time.ZoneId;
import java.util.HashMap;
import java.util.Map;

@Service
@Slf4j
@RequiredArgsConstructor
public class AppleVerificationService {

    private final ObjectMapper objectMapper;
    private final OkHttpClient httpClient = new OkHttpClient();

    @Value("${apple.verification-url.production}")
    private String productionUrl;

    @Value("${apple.verification-url.sandbox}")
    private String sandboxUrl;

    @Value("${apple.shared-secret}")
    private String sharedSecret;

    public AppleVerificationResult verifyReceipt(String receiptData) {
        // Try production first
        AppleVerificationResult result = verifyWithUrl(receiptData, productionUrl);

        // If production returns sandbox error (21007), try sandbox
        if (result.getStatus() == 21007) {
            log.info("Receipt is from sandbox environment, retrying with sandbox URL");
            result = verifyWithUrl(receiptData, sandboxUrl);
        }

        return result;
    }

    private AppleVerificationResult verifyWithUrl(String receiptData, String url) {
        try {
            Map<String, Object> requestBody = new HashMap<>();
            requestBody.put("receipt-data", receiptData);
            requestBody.put("password", sharedSecret);
            requestBody.put("exclude-old-transactions", true);

            String jsonBody = objectMapper.writeValueAsString(requestBody);

            Request request = new Request.Builder()
                    .url(url)
                    .post(RequestBody.create(jsonBody, MediaType.parse("application/json")))
                    .build();

            try (Response response = httpClient.newCall(request).execute()) {
                if (!response.isSuccessful()) {
                    throw new IOException("Unexpected response: " + response);
                }

                String responseBody = response.body().string();
                JsonNode jsonResponse = objectMapper.readTree(responseBody);

                return parseAppleResponse(jsonResponse, responseBody);
            }

        } catch (Exception e) {
            log.error("Error verifying Apple receipt", e);
            return AppleVerificationResult.builder()
                    .valid(false)
                    .status(-1)
                    .message("Verification failed: " + e.getMessage())
                    .build();
        }
    }

    private AppleVerificationResult parseAppleResponse(JsonNode response, String rawResponse) {
        int status = response.get("status").asInt();

        AppleVerificationResult.AppleVerificationResultBuilder resultBuilder = AppleVerificationResult.builder()
                .status(status)
                .valid(status == 0)
                .rawResponse(rawResponse);

        if (status != 0) {
            resultBuilder.message(getStatusMessage(status));
            return resultBuilder.build();
        }

        // Parse receipt info
        JsonNode receipt = response.path("receipt");
        if (receipt.isMissingNode()) {
            resultBuilder.message("No receipt found in response");
            return resultBuilder.build();
        }

        // Get latest receipt info (for subscriptions)
        JsonNode latestReceiptInfo = response.path("latest_receipt_info");
        JsonNode inApp = receipt.path("in_app");

        JsonNode purchaseInfo = null;
        if (!latestReceiptInfo.isMissingNode() && latestReceiptInfo.isArray() && latestReceiptInfo.size() > 0) {
            purchaseInfo = latestReceiptInfo.get(0);
        } else if (!inApp.isMissingNode() && inApp.isArray() && inApp.size() > 0) {
            purchaseInfo = inApp.get(0);
        }

        if (purchaseInfo != null) {
            resultBuilder.transactionId(purchaseInfo.path("transaction_id").asText())
                    .originalTransactionId(purchaseInfo.path("original_transaction_id").asText())
                    .productId(purchaseInfo.path("product_id").asText());

            // Parse dates
            if (purchaseInfo.has("purchase_date_ms")) {
                long purchaseDateMs = purchaseInfo.get("purchase_date_ms").asLong();
                resultBuilder.purchaseDate(
                    LocalDateTime.ofInstant(Instant.ofEpochMilli(purchaseDateMs), ZoneId.systemDefault())
                );
            }

            if (purchaseInfo.has("expires_date_ms")) {
                long expiresDateMs = purchaseInfo.get("expires_date_ms").asLong();
                resultBuilder.expirationDate(
                    LocalDateTime.ofInstant(Instant.ofEpochMilli(expiresDateMs), ZoneId.systemDefault())
                );
            }

            // Check if auto-renewing
            JsonNode pendingRenewalInfo = response.path("pending_renewal_info");
            if (!pendingRenewalInfo.isMissingNode() && pendingRenewalInfo.isArray() && pendingRenewalInfo.size() > 0) {
                JsonNode renewalInfo = pendingRenewalInfo.get(0);
                if (renewalInfo.has("auto_renew_status")) {
                    resultBuilder.autoRenewing("1".equals(renewalInfo.get("auto_renew_status").asText()));
                }
            }
        }

        resultBuilder.message("Receipt is valid");
        return resultBuilder.build();
    }

    private String getStatusMessage(int status) {
        return switch (status) {
            case 21000 -> "The App Store could not read the JSON object you provided.";
            case 21002 -> "The data in the receipt-data property was malformed or missing.";
            case 21003 -> "The receipt could not be authenticated.";
            case 21004 -> "The shared secret you provided does not match the shared secret on file.";
            case 21005 -> "The receipt server is not currently available.";
            case 21006 -> "This receipt is valid but the subscription has expired.";
            case 21007 -> "This receipt is from the test environment.";
            case 21008 -> "This receipt is from the production environment.";
            case 21010 -> "This receipt could not be authorized.";
            default -> "Unknown status code: " + status;
        };
    }

    @lombok.Data
    @lombok.Builder
    public static class AppleVerificationResult {
        private boolean valid;
        private int status;
        private String message;
        private String transactionId;
        private String originalTransactionId;
        private String productId;
        private LocalDateTime purchaseDate;
        private LocalDateTime expirationDate;
        private Boolean autoRenewing;
        private String rawResponse;
    }
}
