<?php

declare(strict_types=1);

namespace Application\Library\Security;

/**
 * The form a password had when it was hashed before the switch to Phalcon 5
 * sanitizers.
 *
 * Until then every password went through the Phalcon 3 "string" sanitizer
 * (FILTER_SANITIZE_STRING: quotes HTML-encoded, tags stripped) and trim()
 * before password_hash(). Passwords are now hashed exactly as typed, so a
 * stored hash created the old way only matches this variant. User::verifyPassword()
 * uses it once per account and then re-hashes the plain password; the class
 * can be deleted when no old hashes remain.
 */
final class LegacyPassword {
	#[\NoDiscard]
	static function variant(#[\SensitiveParameter] string $password): string {
		return str_replace(["'", '"'], ['&#39;', '&#34;'], $password)
			|> (static fn(string $value): string => preg_replace('/<\s+/', '<', $value))
			|> strip_tags(...)
			|> trim(...);
	}
}
