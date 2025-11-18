package com.iap.repository;

import com.iap.model.Subscription;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import java.util.List;
import java.util.Optional;

@Repository
public interface SubscriptionRepository extends JpaRepository<Subscription, Long> {

    List<Subscription> findByUserId(String userId);

    Optional<Subscription> findByUserIdAndProductId(String userId, String productId);

    Page<Subscription> findByUserId(String userId, Pageable pageable);

    Page<Subscription> findByStatus(Subscription.SubscriptionStatus status, Pageable pageable);

    Page<Subscription> findAll(Pageable pageable);
}
