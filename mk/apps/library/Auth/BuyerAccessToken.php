<?php

declare(strict_types=1);

namespace Application\Library\Auth;

use Phalcon\Encryption\Crypt;
use Phalcon\Encryption\Crypt\Exception\Exception as CryptException;

/**
 * Access tokens of the buyer app: the JSON payload encrypted with
 * Phalcon\Encryption\Crypt and made URL-safe.
 *
 * New tokens use Phalcon 5's default signed encryption (HMAC-SHA256), so a
 * tampered token is rejected. Tokens issued before that were encrypted
 * without a signature; they are still accepted so installed apps stay
 * logged in, and are replaced by signed ones on the next login.
 */
final readonly class BuyerAccessToken {
	private const array URL_SAFE = ['+' => '-', '/' => '_', '=' => ','];

	function __construct(#[\SensitiveParameter] private string $key) {}

	#[\NoDiscard]
	function issue(array $payload): string {
		return strtr(new Crypt()->encryptBase64(json_encode($payload), $this->key), self::URL_SAFE);
	}

	/**
	 * The decoded payload, or null when the token cannot be decrypted.
	 */
	#[\NoDiscard]
	function read(#[\SensitiveParameter] string $token): ?object {
		$encrypted = strtr($token, array_flip(self::URL_SAFE));
		try {
			$json = new Crypt()->decryptBase64($encrypted, $this->key);
		} catch (CryptException) {
			try {
				$json = new Crypt(useSigning: false)->decryptBase64($encrypted, $this->key);
			} catch (CryptException) {
				return null;
			}
		}
		$payload = json_decode($json);
		return is_object($payload) ? $payload : null;
	}
}
