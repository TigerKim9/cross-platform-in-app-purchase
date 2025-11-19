# Cross-Platform In-App Purchase Server (Node.js)

Apple App Store와 Google Play Store의 인앱 결제 영수증을 검증하는 Node.js 기반 서버입니다.

## 기능

- Apple App Store 영수증 검증
- Google Play Store 영수증 검증
- 영수증 이력 관리 (PostgreSQL)
- 구독 상태 관리
- 관리자 대시보드 (React)
- RESTful API
- Docker 지원

## 기술 스택

### Backend
- Node.js 18+
- Express.js 4.x
- TypeORM
- PostgreSQL 16

### Frontend
- React 18
- Axios
- React Router

### Infrastructure
- Docker & Docker Compose
- Nginx

## 프로젝트 구조

```
cross-platform-in-app-purchase/
├── backend/                    # Node.js 백엔드
│   ├── src/
│   │   ├── app.js              # Express 서버 진입점
│   │   ├── config/
│   │   │   └── database.js     # TypeORM 설정
│   │   ├── models/
│   │   │   ├── Receipt.js      # 영수증 엔티티
│   │   │   └── Subscription.js # 구독 엔티티
│   │   ├── services/
│   │   │   ├── appleVerificationService.js
│   │   │   ├── googleVerificationService.js
│   │   │   ├── receiptService.js
│   │   │   └── subscriptionService.js
│   │   ├── controllers/
│   │   │   ├── receiptController.js
│   │   │   └── subscriptionController.js
│   │   └── routes/
│   │       ├── receiptRoutes.js
│   │       └── subscriptionRoutes.js
│   ├── package.json
│   ├── Dockerfile
│   └── .env.example
├── frontend/                   # React 프론트엔드
│   ├── src/
│   │   ├── components/         # React 컴포넌트
│   │   ├── api/                # API 클라이언트
│   │   └── App.js
│   ├── package.json
│   ├── Dockerfile
│   └── nginx.conf
├── docker-compose.yml
└── README.md
```

## 시작하기

### 사전 요구사항

- Docker & Docker Compose
- (선택) Node.js 18+ (로컬 개발용)

### 설정

1. 저장소 클론
```bash
git clone <repository-url>
cd cross-platform-in-app-purchase
```

2. 환경 변수 설정
```bash
export APPLE_SHARED_SECRET=your-apple-shared-secret
export GOOGLE_PACKAGE_NAME=com.your.app
```

3. Google Service Account 키 파일 추가
```bash
mkdir -p config
# config/google-service-account.json 파일을 해당 위치에 복사
```

### Docker로 실행

전체 스택을 Docker Compose로 실행:

```bash
docker-compose up -d
```

서비스 접속:
- 프론트엔드 대시보드: http://localhost
- 백엔드 API: http://localhost:8080
- Health Check: http://localhost:8080/health
- PostgreSQL: localhost:5432

서비스 중지:
```bash
docker-compose down
```

데이터까지 삭제:
```bash
docker-compose down -v
```

### 로컬 개발

#### 백엔드 실행

```bash
cd backend
cp .env.example .env
# .env 파일 수정
npm install
npm run dev
```

#### 프론트엔드 실행

```bash
cd frontend
npm install
npm start
```

## 환경 변수

| 변수 | 설명 | 기본값 |
|------|------|--------|
| `DB_HOST` | PostgreSQL 호스트 | localhost |
| `DB_PORT` | PostgreSQL 포트 | 5432 |
| `DB_NAME` | 데이터베이스 이름 | iap_db |
| `DB_USER` | 데이터베이스 사용자 | postgres |
| `DB_PASSWORD` | 데이터베이스 비밀번호 | postgres |
| `PORT` | 서버 포트 | 8080 |
| `APPLE_SHARED_SECRET` | App Store Connect 공유 비밀키 | - |
| `GOOGLE_SERVICE_ACCOUNT_KEY_PATH` | Google 서비스 계정 JSON 경로 | /config/google-service-account.json |
| `GOOGLE_PACKAGE_NAME` | Android 패키지 이름 | - |
| `CORS_ALLOWED_ORIGINS` | 허용할 CORS 오리진 | http://localhost:3000 |

## API 엔드포인트

### 영수증 검증

**POST** `/api/receipts/verify`

Apple 영수증 검증 요청 예시:
```json
{
  "userId": "user123",
  "receiptData": "base64-encoded-receipt-data",
  "platform": "APPLE",
  "productId": "com.example.product"
}
```

Google 영수증 검증 요청 예시:
```json
{
  "userId": "user123",
  "receiptData": "purchase-token",
  "platform": "GOOGLE",
  "packageName": "com.your.app",
  "subscriptionId": "monthly_subscription"
}
```

응답 예시:
```json
{
  "valid": true,
  "status": "VALID",
  "message": "Receipt is valid",
  "receipt": {
    "id": 1,
    "transactionId": "1000000123456789",
    "productId": "com.example.product",
    "platform": "APPLE",
    "purchaseDate": "2024-01-15T10:30:00.000Z",
    "expirationDate": "2024-02-15T10:30:00.000Z",
    "isSubscription": true,
    "autoRenewing": true
  }
}
```

### 영수증 조회

**GET** `/api/receipts`
- 모든 영수증 조회 (페이지네이션)
- 파라미터: `page`, `size`, `sortBy`, `sortDir`

**GET** `/api/receipts/user/{userId}`
- 특정 사용자의 영수증 조회

**GET** `/api/receipts/platform/{platform}`
- 플랫폼별 영수증 조회 (APPLE 또는 GOOGLE)

### 구독 조회

**GET** `/api/subscriptions`
- 모든 구독 조회 (페이지네이션)

**GET** `/api/subscriptions/user/{userId}`
- 특정 사용자의 구독 조회

**GET** `/api/subscriptions/status/{status}`
- 상태별 구독 조회 (ACTIVE, EXPIRED, CANCELLED 등)

## 데이터베이스 스키마

### receipts 테이블
- `id`: 영수증 ID (PK)
- `user_id`: 사용자 ID
- `transaction_id`: 트랜잭션 ID
- `product_id`: 제품 ID
- `platform`: 플랫폼 (APPLE/GOOGLE)
- `status`: 상태 (VALID, INVALID, EXPIRED, REFUNDED)
- `receipt_data`: 원본 영수증 데이터
- `verification_response`: 검증 응답 데이터
- `purchase_date`: 구매 일시
- `expiration_date`: 만료 일시
- `created_at`: 생성 일시
- `updated_at`: 수정 일시

### subscriptions 테이블
- `id`: 구독 ID (PK)
- `user_id`: 사용자 ID
- `product_id`: 제품 ID
- `platform`: 플랫폼 (APPLE/GOOGLE)
- `status`: 상태 (ACTIVE, EXPIRED, CANCELLED, GRACE_PERIOD, BILLING_RETRY)
- `start_date`: 시작 일시
- `expiration_date`: 만료 일시
- `cancelled_date`: 취소 일시
- `auto_renewing`: 자동 갱신 여부
- `created_at`: 생성 일시
- `updated_at`: 수정 일시

## 설정

### Apple App Store

1. App Store Connect에서 Shared Secret 생성:
   - App Store Connect > 앱 > 앱 내 구입 > 공유 암호

2. 환경 변수에 Shared Secret 설정:
```bash
export APPLE_SHARED_SECRET=your-shared-secret
```

### Google Play Store

1. Google Cloud Console에서 Service Account 생성:
   - IAM 및 관리자 > 서비스 계정 > 서비스 계정 만들기

2. Google Play Console에서 API 액세스 권한 부여:
   - 설정 > API 액세스 > Google Play Android Developer API 연결

3. Service Account JSON 키를 `config/google-service-account.json`에 저장

4. 환경 변수에 패키지명 설정:
```bash
export GOOGLE_PACKAGE_NAME=com.your.app
```

## 주요 기능 설명

### Apple 영수증 검증
- Production과 Sandbox 환경 자동 전환
- 구독 및 일회성 구매 지원
- 자동 갱신 상태 추적
- 영수증 만료 처리

### Google 영수증 검증
- Google Play Developer API v3 사용
- 제품 구매와 구독 검증 분리
- 실시간 구독 상태 확인
- 취소 및 환불 처리

### 대시보드
- 전체 통계 대시보드
- 영수증 목록 및 필터링
- 구독 관리
- 영수증 실시간 검증

## 브랜치 구조

이 레포지토리는 브랜치별로 다른 언어 버전의 서버를 제공합니다:

| 브랜치 | 언어 | 설명 |
|--------|------|------|
| `main` | Java | Spring Boot 3.2.0 버전 |
| 현재 브랜치 | Node.js | Express.js 버전 |

## 보안 고려사항

- 환경 변수로 민감 정보 관리
- Google Service Account 키 보안 유지
- CORS 설정으로 허용된 도메인만 접근
- API 키 검증 (필요시 추가 구현)

## 라이선스

MIT

## 문의

이슈나 질문이 있으시면 GitHub Issues를 통해 연락주세요.
