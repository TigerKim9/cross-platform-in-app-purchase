package com.iap.service;

import com.iap.dto.SubscriptionResponse;
import com.iap.model.Subscription;
import com.iap.repository.SubscriptionRepository;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.stereotype.Service;

import java.time.LocalDateTime;
import java.util.List;
import java.util.stream.Collectors;

@Service
@Slf4j
@RequiredArgsConstructor
public class SubscriptionService {

    private final SubscriptionRepository subscriptionRepository;

    public Page<SubscriptionResponse> getAllSubscriptions(Pageable pageable) {
        return subscriptionRepository.findAll(pageable)
                .map(this::convertToResponse);
    }

    public List<SubscriptionResponse> getSubscriptionsByUserId(String userId) {
        return subscriptionRepository.findByUserId(userId).stream()
                .map(this::convertToResponse)
                .collect(Collectors.toList());
    }

    public Page<SubscriptionResponse> getSubscriptionsByStatus(
            Subscription.SubscriptionStatus status, Pageable pageable) {
        return subscriptionRepository.findByStatus(status, pageable)
                .map(this::convertToResponse);
    }

    private SubscriptionResponse convertToResponse(Subscription subscription) {
        LocalDateTime now = LocalDateTime.now();
        boolean isActive = subscription.getStatus() == Subscription.SubscriptionStatus.ACTIVE
                && subscription.getExpirationDate() != null
                && subscription.getExpirationDate().isAfter(now);

        return SubscriptionResponse.builder()
                .id(subscription.getId())
                .userId(subscription.getUserId())
                .productId(subscription.getProductId())
                .platform(subscription.getPlatform())
                .status(subscription.getStatus())
                .startDate(subscription.getStartDate())
                .expirationDate(subscription.getExpirationDate())
                .cancelledDate(subscription.getCancelledDate())
                .autoRenewing(subscription.getAutoRenewing())
                .isActive(isActive)
                .build();
    }
}
