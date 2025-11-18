package com.iap.dto;

import com.iap.model.Receipt;
import com.iap.model.Subscription;
import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Data;
import lombok.NoArgsConstructor;

import java.time.LocalDateTime;

@Data
@Builder
@NoArgsConstructor
@AllArgsConstructor
public class SubscriptionResponse {

    private Long id;
    private String userId;
    private String productId;
    private Receipt.Platform platform;
    private Subscription.SubscriptionStatus status;
    private LocalDateTime startDate;
    private LocalDateTime expirationDate;
    private LocalDateTime cancelledDate;
    private Boolean autoRenewing;
    private Boolean isActive;
}
