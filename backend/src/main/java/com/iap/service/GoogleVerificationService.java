package com.iap.service;

import com.google.api.client.googleapis.auth.oauth2.GoogleCredential;
import com.google.api.client.googleapis.javanet.GoogleNetHttpTransport;
import com.google.api.client.http.HttpTransport;
import com.google.api.client.json.JsonFactory;
import com.google.api.client.json.jackson2.JacksonFactory;
import com.google.api.services.androidpublisher.AndroidPublisher;
import com.google.api.services.androidpublisher.AndroidPublisherScopes;
import com.google.api.services.androidpublisher.model.ProductPurchase;
import com.google.api.services.androidpublisher.model.SubscriptionPurchase;
import lombok.extern.slf4j.Slf4j;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;

import java.io.FileInputStream;
import java.io.IOException;
import java.time.Instant;
import java.time.LocalDateTime;
import java.time.ZoneId;
import java.util.Collections;

@Service
@Slf4j
public class GoogleVerificationService {

    @Value("${google.service-account-key-path}")
    private String serviceAccountKeyPath;

    @Value("${google.package-name}")
    private String packageName;

    private AndroidPublisher androidPublisher;

    private AndroidPublisher getAndroidPublisher() throws Exception {
        if (androidPublisher == null) {
            HttpTransport httpTransport = GoogleNetHttpTransport.newTrustedTransport();
            JsonFactory jsonFactory = JacksonFactory.getDefaultInstance();

            GoogleCredential credential = GoogleCredential
                    .fromStream(new FileInputStream(serviceAccountKeyPath), httpTransport, jsonFactory)
                    .createScoped(Collections.singleton(AndroidPublisherScopes.ANDROIDPUBLISHER));

            androidPublisher = new AndroidPublisher.Builder(httpTransport, jsonFactory, credential)
                    .setApplicationName("In-App Purchase Server")
                    .build();
        }
        return androidPublisher;
    }

    public GoogleVerificationResult verifySubscription(String subscriptionId, String purchaseToken) {
        try {
            AndroidPublisher publisher = getAndroidPublisher();
            SubscriptionPurchase purchase = publisher.purchases().subscriptions()
                    .get(packageName, subscriptionId, purchaseToken)
                    .execute();

            return parseSubscriptionPurchase(purchase, subscriptionId, purchaseToken);

        } catch (Exception e) {
            log.error("Error verifying Google subscription", e);
            return GoogleVerificationResult.builder()
                    .valid(false)
                    .message("Verification failed: " + e.getMessage())
                    .build();
        }
    }

    public GoogleVerificationResult verifyProduct(String productId, String purchaseToken) {
        try {
            AndroidPublisher publisher = getAndroidPublisher();
            ProductPurchase purchase = publisher.purchases().products()
                    .get(packageName, productId, purchaseToken)
                    .execute();

            return parseProductPurchase(purchase, productId, purchaseToken);

        } catch (Exception e) {
            log.error("Error verifying Google product", e);
            return GoogleVerificationResult.builder()
                    .valid(false)
                    .message("Verification failed: " + e.getMessage())
                    .build();
        }
    }

    private GoogleVerificationResult parseSubscriptionPurchase(
            SubscriptionPurchase purchase, String subscriptionId, String purchaseToken) {

        // 0 = purchased, 1 = cancelled, others = on hold, in grace period, etc.
        Integer paymentState = purchase.getPaymentState();
        boolean valid = paymentState != null && paymentState == 1;

        GoogleVerificationResult.GoogleVerificationResultBuilder resultBuilder = GoogleVerificationResult.builder()
                .valid(valid)
                .productId(subscriptionId)
                .purchaseToken(purchaseToken)
                .isSubscription(true);

        if (purchase.getStartTimeMillis() != null) {
            resultBuilder.purchaseDate(
                LocalDateTime.ofInstant(Instant.ofEpochMilli(purchase.getStartTimeMillis()), ZoneId.systemDefault())
            );
        }

        if (purchase.getExpiryTimeMillis() != null) {
            resultBuilder.expirationDate(
                LocalDateTime.ofInstant(Instant.ofEpochMilli(purchase.getExpiryTimeMillis()), ZoneId.systemDefault())
            );
        }

        if (purchase.getAutoRenewing() != null) {
            resultBuilder.autoRenewing(purchase.getAutoRenewing());
        }

        if (purchase.getOrderId() != null) {
            resultBuilder.orderId(purchase.getOrderId());
        }

        // Check cancellation
        if (purchase.getCancelReason() != null) {
            resultBuilder.message("Subscription cancelled. Reason: " + purchase.getCancelReason());
        } else if (valid) {
            resultBuilder.message("Subscription is valid");
        } else {
            resultBuilder.message("Subscription payment not completed");
        }

        return resultBuilder.build();
    }

    private GoogleVerificationResult parseProductPurchase(
            ProductPurchase purchase, String productId, String purchaseToken) {

        // 0 = purchased, 1 = cancelled
        Integer purchaseState = purchase.getPurchaseState();
        boolean valid = purchaseState != null && purchaseState == 0;

        GoogleVerificationResult.GoogleVerificationResultBuilder resultBuilder = GoogleVerificationResult.builder()
                .valid(valid)
                .productId(productId)
                .purchaseToken(purchaseToken)
                .isSubscription(false);

        if (purchase.getPurchaseTimeMillis() != null) {
            resultBuilder.purchaseDate(
                LocalDateTime.ofInstant(Instant.ofEpochMilli(purchase.getPurchaseTimeMillis()), ZoneId.systemDefault())
            );
        }

        if (purchase.getOrderId() != null) {
            resultBuilder.orderId(purchase.getOrderId());
        }

        if (valid) {
            resultBuilder.message("Product purchase is valid");
        } else {
            resultBuilder.message("Product purchase was cancelled or refunded");
        }

        return resultBuilder.build();
    }

    @lombok.Data
    @lombok.Builder
    public static class GoogleVerificationResult {
        private boolean valid;
        private String message;
        private String productId;
        private String purchaseToken;
        private String orderId;
        private LocalDateTime purchaseDate;
        private LocalDateTime expirationDate;
        private Boolean autoRenewing;
        private Boolean isSubscription;
    }
}
