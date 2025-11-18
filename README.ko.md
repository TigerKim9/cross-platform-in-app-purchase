# 크로스 플랫폼 인앱 결제 서버

## 빠른 시작 가이드

### 1. 환경 설정

```bash
# 저장소 클론
git clone <repository-url>
cd cross-platform-in-app-purchase

# 환경 변수 파일 생성
cp .env.example .env
```

### 2. Apple App Store 설정

1. **Shared Secret 발급**
   - [App Store Connect](https://appstoreconnect.apple.com/) 접속
   - 앱 선택 > 일반 > 앱 정보 > 앱 내 구입 > 공유 암호
   - "공유 암호 생성" 클릭
   - 생성된 암호를 복사

2. **.env 파일에 추가**
```env
APPLE_SHARED_SECRET=복사한_공유_암호
```

### 3. Google Play Store 설정

1. **Google Cloud Console에서 Service Account 생성**
   - [Google Cloud Console](https://console.cloud.google.com/) 접속
   - 프로젝트 선택 또는 생성
   - IAM 및 관리자 > 서비스 계정 > 서비스 계정 만들기
   - 이름: "In-App Purchase Server" (원하는 이름)
   - 역할: "Service Account User" 추가
   - JSON 키 생성 및 다운로드

2. **Google Play Console에서 API 연결**
   - [Google Play Console](https://play.google.com/console) 접속
   - 설정 > API 액세스
   - "새 서비스 계정 연결" 클릭
   - 위에서 생성한 Service Account 선택
   - 권한 부여: "재무 데이터 보기", "앱 정보 및 다운로드 데이터 보기"

3. **Service Account 키 파일 저장**
```bash
mkdir -p config
# 다운로드한 JSON 파일을 config/google-service-account.json으로 복사
cp ~/Downloads/your-service-account-key.json config/google-service-account.json
```

4. **.env 파일에 패키지명 추가**
```env
GOOGLE_PACKAGE_NAME=com.your.app
```

### 4. Docker로 실행

```bash
# 모든 서비스 시작 (PostgreSQL, Backend, Frontend)
docker-compose up -d

# 로그 확인
docker-compose logs -f

# 서비스 중지
docker-compose down
```

### 5. 접속

- **프론트엔드 대시보드**: http://localhost
- **백엔드 API**: http://localhost:8080
- **API 문서**: http://localhost:8080/api

## 사용 방법

### 웹 대시보드 사용

1. **브라우저에서 http://localhost 접속**

2. **영수증 검증하기**
   - "Verify Receipt" 메뉴 클릭
   - 필수 정보 입력:
     - User ID: 사용자 고유 ID
     - Platform: Apple 또는 Google 선택
     - Receipt Data: 영수증 데이터 또는 Purchase Token

3. **영수증 목록 보기**
   - "Receipts" 메뉤 클릭
   - 검증된 모든 영수증 확인

4. **구독 관리**
   - "Subscriptions" 메뉴 클릭
   - 활성 구독 및 만료된 구독 확인

### API로 영수증 검증

#### Apple 영수증 검증

```bash
curl -X POST http://localhost:8080/api/receipts/verify \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "user123",
    "platform": "APPLE",
    "receiptData": "BASE64_ENCODED_RECEIPT_DATA"
  }'
```

#### Google 구독 검증

```bash
curl -X POST http://localhost:8080/api/receipts/verify \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "user123",
    "platform": "GOOGLE",
    "receiptData": "PURCHASE_TOKEN",
    "subscriptionId": "monthly_subscription",
    "packageName": "com.your.app"
  }'
```

#### Google 제품 구매 검증

```bash
curl -X POST http://localhost:8080/api/receipts/verify \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "user123",
    "platform": "GOOGLE",
    "receiptData": "PURCHASE_TOKEN",
    "productId": "product_id",
    "packageName": "com.your.app"
  }'
```

## 로컬 개발 환경

### PostgreSQL 직접 실행

```bash
# PostgreSQL만 Docker로 실행
docker run -d \
  --name iap-postgres \
  -e POSTGRES_DB=iap_db \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -p 5432:5432 \
  postgres:16-alpine
```

### 백엔드 개발

```bash
cd backend

# Maven으로 실행
mvn spring-boot:run

# 또는 IDE(IntelliJ, Eclipse)에서 InAppPurchaseApplication.java 실행
```

### 프론트엔드 개발

```bash
cd frontend

# 의존성 설치
npm install

# 개발 서버 실행 (http://localhost:3000)
npm start

# 프로덕션 빌드
npm run build
```

## 문제 해결

### Docker 관련

**컨테이너가 시작되지 않을 때:**
```bash
# 로그 확인
docker-compose logs backend
docker-compose logs frontend
docker-compose logs postgres

# 모든 컨테이너 재시작
docker-compose restart

# 완전히 재구성
docker-compose down -v
docker-compose up -d --build
```

### 백엔드 관련

**PostgreSQL 연결 오류:**
- PostgreSQL 컨테이너가 실행 중인지 확인: `docker ps`
- `.env` 파일의 데이터베이스 설정 확인

**Google API 오류:**
- Service Account JSON 파일 경로 확인: `config/google-service-account.json`
- Google Play Console에서 API 액세스 권한 확인
- Service Account에 올바른 권한이 부여되었는지 확인

**Apple 검증 오류:**
- Shared Secret이 올바른지 확인
- 영수증 데이터가 Base64로 인코딩되었는지 확인
- Sandbox/Production 환경 확인

### 프론트엔드 관련

**API 연결 오류:**
- 백엔드 서버가 실행 중인지 확인: http://localhost:8080
- CORS 설정 확인 (`.env`의 `CORS_ALLOWED_ORIGINS`)

## 배포

### 프로덕션 환경 변수 설정

```env
# .env.production
APPLE_SHARED_SECRET=실제_공유_암호
GOOGLE_SERVICE_ACCOUNT_KEY_PATH=/config/google-service-account.json
GOOGLE_PACKAGE_NAME=실제_패키지명
DB_PASSWORD=강력한_비밀번호
CORS_ALLOWED_ORIGINS=https://yourdomain.com
```

### Docker Compose로 배포

```bash
# 프로덕션 환경으로 빌드
docker-compose -f docker-compose.yml up -d --build

# 상태 확인
docker-compose ps
```

## 데이터 백업

### PostgreSQL 백업

```bash
# 백업
docker exec iap-postgres pg_dump -U postgres iap_db > backup.sql

# 복원
docker exec -i iap-postgres psql -U postgres iap_db < backup.sql
```

## 추가 기능 구현 아이디어

- [ ] Webhook 지원 (Apple Server Notifications, Google Real-time Developer Notifications)
- [ ] 관리자 인증 및 권한 관리
- [ ] 영수증 자동 갱신 체크 (스케줄러)
- [ ] 통계 및 리포트 기능
- [ ] 알림 기능 (구독 만료 임박 등)
- [ ] API 키 기반 인증
- [ ] 환불 처리 자동화

## 참고 자료

- [Apple: In-App Purchase](https://developer.apple.com/in-app-purchase/)
- [Apple: verifyReceipt API](https://developer.apple.com/documentation/appstorereceipts/verifyreceipt)
- [Google: Google Play Billing](https://developer.android.com/google/play/billing)
- [Google: Play Developer API](https://developers.google.com/android-publisher)

## 지원

문제가 발생하거나 질문이 있으시면:
1. GitHub Issues에 등록
2. 로그 파일 첨부 (`docker-compose logs`)
3. 환경 정보 제공 (OS, Docker 버전 등)
