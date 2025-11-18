package com.iap.controller;

import com.iap.dto.VerifyReceiptRequest;
import com.iap.dto.VerifyReceiptResponse;
import com.iap.model.Receipt;
import com.iap.service.ReceiptService;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Pageable;
import org.springframework.data.domain.Sort;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/api/receipts")
@RequiredArgsConstructor
@CrossOrigin(origins = "${cors.allowed-origins}")
public class ReceiptController {

    private final ReceiptService receiptService;

    @PostMapping("/verify")
    public ResponseEntity<VerifyReceiptResponse> verifyReceipt(
            @Valid @RequestBody VerifyReceiptRequest request) {
        VerifyReceiptResponse response = receiptService.verifyReceipt(request);
        return ResponseEntity.ok(response);
    }

    @GetMapping
    public ResponseEntity<Page<Receipt>> getAllReceipts(
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "20") int size,
            @RequestParam(defaultValue = "createdAt") String sortBy,
            @RequestParam(defaultValue = "DESC") String sortDir) {

        Sort.Direction direction = sortDir.equalsIgnoreCase("ASC") ?
            Sort.Direction.ASC : Sort.Direction.DESC;
        Pageable pageable = PageRequest.of(page, size, Sort.by(direction, sortBy));

        Page<Receipt> receipts = receiptService.getAllReceipts(pageable);
        return ResponseEntity.ok(receipts);
    }

    @GetMapping("/user/{userId}")
    public ResponseEntity<List<Receipt>> getReceiptsByUserId(@PathVariable String userId) {
        List<Receipt> receipts = receiptService.getReceiptsByUserId(userId);
        return ResponseEntity.ok(receipts);
    }

    @GetMapping("/platform/{platform}")
    public ResponseEntity<Page<Receipt>> getReceiptsByPlatform(
            @PathVariable String platform,
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "20") int size) {

        Receipt.Platform platformEnum = Receipt.Platform.valueOf(platform.toUpperCase());
        Pageable pageable = PageRequest.of(page, size, Sort.by(Sort.Direction.DESC, "createdAt"));

        Page<Receipt> receipts = receiptService.getReceiptsByPlatform(platformEnum, pageable);
        return ResponseEntity.ok(receipts);
    }
}
