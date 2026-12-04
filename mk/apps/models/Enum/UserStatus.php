<?php

declare(strict_types=1);

namespace Application\Models\Enum;

/**
 * Values stored in users.status.
 */
enum UserStatus: int {
	case Hold      = 0;
	case Active    = 1;
	case Suspended = -1;

	/**
	 * Label used by views and the backend filters (same strings as User::STATUS).
	 */
	function label(): string {
		return match ($this) {
			self::Hold      => 'HOLD',
			self::Active    => 'ACTIVE',
			self::Suspended => 'SUSPENDED',
		};
	}
}
