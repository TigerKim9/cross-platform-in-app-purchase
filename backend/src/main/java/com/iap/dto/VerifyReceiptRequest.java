package com.iap.dto;

import jakarta.validation.constraints.NotBlank;
import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Data;
import lombok.NoArgsConstructor;

@Data
@Builder
@NoArgsConstructor
@AllArgsConstructor
public class VerifyReceiptRequest {

    @NotBlank(message = "User ID is required")
    private String userId;

    @NotBlank(message = "Receipt data is required")
    private String receiptData;

    @NotBlank(message = "Platform is required (APPLE or GOOGLE)")
    private String platform;

    private String productId;

    // For Google Play
    private String packageName;
    private String subscriptionId;
}
