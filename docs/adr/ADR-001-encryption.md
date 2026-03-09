# ADR-001: Wallet Encryption Method

## Status
Accepted

## Context
CliMaxGo는 프라이빗키를 로컬 파일에 저장한다. 공격자가 파일에 접근하더라도 비밀번호 없이는 키를 복호화할 수 없어야 한다.

## Decision

### Key Derivation: Argon2id
- 비밀번호 → 암호화 키 파생에 **Argon2id** 사용
- 파라미터: time=3, memory=64MB, threads=4, keyLen=32
- 이유: bcrypt/scrypt 대비 GPU/ASIC 공격 저항성이 가장 높음 (Password Hashing Competition 우승)

### Symmetric Encryption: XChaCha20-Poly1305
- 파생된 키로 프라이빗키를 **XChaCha20-Poly1305** 암호화
- 이유:
  - 24-byte nonce → nonce 충돌 확률 무시 가능 (AES-GCM의 12-byte 대비 안전)
  - Go 표준 라이브러리 `golang.org/x/crypto` 지원
  - 성능 우수, 구현 검증됨

### File Format
```
[version: 1 byte]       # 향후 포맷 변경 대비
[salt: 16 bytes]         # Argon2id salt
[nonce: 24 bytes]        # XChaCha20 nonce
[ciphertext: 48 bytes]   # encrypted key (32) + auth tag (16)
```
총 89 bytes.

### Memory Handling
- 복호화된 프라이빗키는 사용 후 즉시 `memguard` 또는 수동 제로화
- Go GC가 메모리를 복사할 수 있으므로 `memguard.LockedBuffer` 권장

## Alternatives Considered

| Option | Rejected Reason |
|--------|----------------|
| AES-256-GCM | 12-byte nonce, nonce 재사용 시 치명적 |
| scrypt | Argon2id 대비 GPU 저항성 낮음 |
| NaCl secretbox | XSalsa20, 동작하지만 Argon2id와 조합 시 XChaCha20이 더 현대적 |
| macOS Keychain | macOS 전용, 파일 기반이 이식성 높음 |

## Consequences
- `golang.org/x/crypto` 의존성 추가
- Argon2id 파라미터가 높으면 저사양 기기에서 unlock 느릴 수 있음 (1-2초 허용)
- 비밀번호 분실 시 복구 불가 (의도된 설계)
