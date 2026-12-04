<?php

declare(strict_types=1);

namespace Application\Models\Enum;

/**
 * Values stored in payments.status.
 */
enum PaymentStatus: int {
	case Pending  = 0;
	case Rejected = -1;
	case Accepted = 1;

	function label(): string {
		return match ($this) {
			self::Pending  => 'Menunggu Konfirmasi',
			self::Rejected => 'Ditolak',
			self::Accepted => 'Diterima',
		};
	}
}
