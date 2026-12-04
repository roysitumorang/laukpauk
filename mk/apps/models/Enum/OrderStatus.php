<?php

declare(strict_types=1);

namespace Application\Models\Enum;

/**
 * Values stored in orders.status.
 */
enum OrderStatus: int {
	case Cancelled = -1;
	case Hold      = 0;
	case Completed = 1;

	function label(): string {
		return match ($this) {
			self::Cancelled => 'CANCELLED',
			self::Hold      => 'HOLD',
			self::Completed => 'COMPLETED',
		};
	}

	/**
	 * Delivery status shown to mobile app users.
	 */
	function deliveryLabel(): string {
		return match ($this) {
			self::Completed => 'Selesai',
			self::Cancelled => 'Dibatalkan',
			self::Hold      => 'Sedang Diproses',
		};
	}

	/**
	 * Delivery status for a raw orders.status value; unknown values count as in progress.
	 */
	static function deliveryLabelOf(int|string|null $status): string {
		return self::tryFrom((int) $status)?->deliveryLabel() ?? self::Hold->deliveryLabel();
	}
}
