package com.iap.service;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.iap.dto.VerifyReceiptRequest;
import com.iap.dto.VerifyReceiptResponse;
import com.iap.model.Receipt;
import com.iap.model.Subscription;
import com.iap.repository.ReceiptRepository;
import com.iap.repository.SubscriptionRepository;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;
import java.util.List;

@Service
@Slf4j
@RequiredArgsConstructor
public class ReceiptService {

    private final ReceiptRepository receiptRepository;
    private final SubscriptionRepository subscriptionRepository;
    private final AppleVerificationService appleVerificationService;
    private final GoogleVerificationService googleVerificationService;
    private final ObjectMapper objectMapper;

    @Transactional
    public VerifyReceiptResponse verifyReceipt(VerifyReceiptRequest request) {
        try {
            Receipt.Platform platform = Receipt.Platform.valueOf(request.getPlatform().toUpperCase());

            if (platform == Receipt.Platform.APPLE) {
                return verifyAppleReceipt(request);
            } else if (platform == Receipt.Platform.GOOGLE) {
                return verifyGoogleReceipt(request);
            } else {
                throw new IllegalArgumentException("Unsupported platform: " + request.getPlatform());
            }

        } catch (Exception e) {
            log.error("Error verifying receipt", e);
            return VerifyReceiptResponse.builder()
                    .valid(false)
                    .status("ERROR")
                    .message("Verification failed: " + e.getMessage())
                    .build();
        }
    }

    private VerifyReceiptResponse verifyAppleReceipt(VerifyReceiptRequest request) {
        AppleVerificationService.AppleVerificationResult appleResult =
                appleVerificationService.verifyReceipt(request.getReceiptData());

        Receipt receipt = Receipt.builder()
                .userId(request.getUserId())
                .transactionId(appleResult.getTransactionId())
                .productId(appleResult.getProductId())
                .platform(Receipt.Platform.APPLE)
                .status(appleResult.isValid() ? Receipt.ReceiptStatus.VALID : Receipt.ReceiptStatus.INVALID)
                .receiptData(request.getReceiptData())
                .verificationResponse(appleResult.getRawResponse())
                .purchaseDate(appleResult.getPurchaseDate())
                .expirationDate(appleResult.getExpirationDate())
                .build();

        receipt = receiptRepository.save(receipt);

        // If it's a subscription, update subscription table
        boolean isSubscription = appleResult.getExpirationDate() != null;
        if (isSubscription && appleResult.isValid()) {
            updateSubscription(
                    request.getUserId(),
                    appleResult.getProductId(),
                    Receipt.Platform.APPLE,
                    appleResult.getPurchaseDate(),
                    appleResult.getExpirationDate(),
                    appleResult.getAutoRenewing()
            );
        }

        return VerifyReceiptResponse.builder()
                .valid(appleResult.isValid())
                .status(appleResult.isValid() ? "VALID" : "INVALID")
                .message(appleResult.getMessage())
                .receipt(VerifyReceiptResponse.ReceiptDetails.builder()
                        .id(receipt.getId())
                        .transactionId(appleResult.getTransactionId())
                        .productId(appleResult.getProductId())
                        .platform(Receipt.Platform.APPLE)
                        .purchaseDate(appleResult.getPurchaseDate())
                        .expirationDate(appleResult.getExpirationDate())
                        .isSubscription(isSubscription)
                        .autoRenewing(appleResult.getAutoRenewing())
                        .build())
                .build();
    }

    private VerifyReceiptResponse verifyGoogleReceipt(VerifyReceiptRequest request) {
        GoogleVerificationService.GoogleVerificationResult googleResult;

        // Determine if it's a subscription or product purchase
        if (request.getSubscriptionId() != null) {
            googleResult = googleVerificationService.verifySubscription(
                    request.getSubscriptionId(),
                    request.getReceiptData()
            );
        } else {
            googleResult = googleVerificationService.verifyProduct(
                    request.getProductId(),
                    request.getReceiptData()
            );
        }

        String transactionId = googleResult.getOrderId() != null ?
                googleResult.getOrderId() : request.getReceiptData();

        Receipt receipt = Receipt.builder()
                .userId(request.getUserId())
                .transactionId(transactionId)
                .productId(googleResult.getProductId())
                .platform(Receipt.Platform.GOOGLE)
                .status(googleResult.isValid() ? Receipt.ReceiptStatus.VALID : Receipt.ReceiptStatus.INVALID)
                .receiptData(request.getReceiptData())
                .verificationResponse(convertToJson(googleResult))
                .purchaseDate(googleResult.getPurchaseDate())
                .expirationDate(googleResult.getExpirationDate())
                .build();

        receipt = receiptRepository.save(receipt);

        // If it's a subscription, update subscription table
        if (googleResult.getIsSubscription() != null && googleResult.getIsSubscription() && googleResult.isValid()) {
            updateSubscription(
                    request.getUserId(),
                    googleResult.getProductId(),
                    Receipt.Platform.GOOGLE,
                    googleResult.getPurchaseDate(),
                    googleResult.getExpirationDate(),
                    googleResult.getAutoRenewing()
            );
        }

        return VerifyReceiptResponse.builder()
                .valid(googleResult.isValid())
                .status(googleResult.isValid() ? "VALID" : "INVALID")
                .message(googleResult.getMessage())
                .receipt(VerifyReceiptResponse.ReceiptDetails.builder()
                        .id(receipt.getId())
                        .transactionId(transactionId)
                        .productId(googleResult.getProductId())
                        .platform(Receipt.Platform.GOOGLE)
                        .purchaseDate(googleResult.getPurchaseDate())
                        .expirationDate(googleResult.getExpirationDate())
                        .isSubscription(googleResult.getIsSubscription())
                        .autoRenewing(googleResult.getAutoRenewing())
                        .build())
                .build();
    }

    private void updateSubscription(String userId, String productId, Receipt.Platform platform,
                                     LocalDateTime startDate, LocalDateTime expirationDate, Boolean autoRenewing) {
        Subscription subscription = subscriptionRepository
                .findByUserIdAndProductId(userId, productId)
                .orElse(Subscription.builder()
                        .userId(userId)
                        .productId(productId)
                        .platform(platform)
                        .build());

        subscription.setStartDate(startDate);
        subscription.setExpirationDate(expirationDate);
        subscription.setAutoRenewing(autoRenewing);

        // Determine status
        LocalDateTime now = LocalDateTime.now();
        if (expirationDate != null && expirationDate.isAfter(now)) {
            subscription.setStatus(Subscription.SubscriptionStatus.ACTIVE);
        } else {
            subscription.setStatus(Subscription.SubscriptionStatus.EXPIRED);
        }

        subscriptionRepository.save(subscription);
    }

    public Page<Receipt> getAllReceipts(Pageable pageable) {
        return receiptRepository.findAll(pageable);
    }

    public List<Receipt> getReceiptsByUserId(String userId) {
        return receiptRepository.findByUserId(userId);
    }

    public Page<Receipt> getReceiptsByPlatform(Receipt.Platform platform, Pageable pageable) {
        return receiptRepository.findByPlatform(platform, pageable);
    }

    private String convertToJson(Object obj) {
        try {
            return objectMapper.writeValueAsString(obj);
        } catch (Exception e) {
            return obj.toString();
        }
    }
}
