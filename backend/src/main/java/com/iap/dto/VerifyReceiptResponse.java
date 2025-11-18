package com.iap.dto;

import com.iap.model.Receipt;
import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Data;
import lombok.NoArgsConstructor;

import java.time.LocalDateTime;

@Data
@Builder
@NoArgsConstructor
@AllArgsConstructor
public class VerifyReceiptResponse {

    private boolean valid;
    private String status;
    private String message;
    private ReceiptDetails receipt;

    @Data
    @Builder
    @NoArgsConstructor
    @AllArgsConstructor
    public static class ReceiptDetails {
        private Long id;
        private String transactionId;
        private String productId;
        private Receipt.Platform platform;
        private LocalDateTime purchaseDate;
        private LocalDateTime expirationDate;
        private Boolean isSubscription;
        private Boolean autoRenewing;
    }
}
