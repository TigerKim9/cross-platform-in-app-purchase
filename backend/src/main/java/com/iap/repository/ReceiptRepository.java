package com.iap.repository;

import com.iap.model.Receipt;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import java.util.List;
import java.util.Optional;

@Repository
public interface ReceiptRepository extends JpaRepository<Receipt, Long> {

    Optional<Receipt> findByTransactionId(String transactionId);

    List<Receipt> findByUserId(String userId);

    Page<Receipt> findByUserId(String userId, Pageable pageable);

    Page<Receipt> findByPlatform(Receipt.Platform platform, Pageable pageable);

    Page<Receipt> findByStatus(Receipt.ReceiptStatus status, Pageable pageable);

    Page<Receipt> findAll(Pageable pageable);
}
