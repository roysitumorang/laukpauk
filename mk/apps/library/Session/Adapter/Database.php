<?php

declare(strict_types=1);

namespace Application\Library\Session\Adapter;

use Override;
use Phalcon\Db\Adapter\AdapterInterface;
use Phalcon\Db\Column;
use Phalcon\Db\Enum;
use SessionHandlerInterface;
use SessionIdInterface;
use SessionUpdateTimestampHandlerInterface;

/**
 * Database session handler for Phalcon\Session\Manager::setAdapter().
 *
 * Phalcon 5 ships file, Redis and Memcached session adapters only; sessions
 * here stay in the "sessions" table (id, user_id, ip_address, user_agent,
 * data, last_activity) so existing rows and the user_id column keep working.
 *
 * PHP 8.6 deprecates handlers that implement only SessionHandlerInterface,
 * and turns session.use_strict_mode on by default, so this handler also
 * creates and validates session IDs and refreshes timestamps itself.
 */
final class Database implements SessionHandlerInterface, SessionIdInterface, SessionUpdateTimestampHandlerInterface {
	private const array COLUMNS = ['id', 'user_id', 'ip_address', 'user_agent', 'data', 'last_activity'];

	/** @var array<string, string> */
	public private(set) array $columns;

	function __construct(
		private readonly AdapterInterface $connection,
		private readonly string $table,
		array $columns = [],
	) {
		$this->columns = array_combine(
			self::COLUMNS,
			array_map(
				static fn(string $column): string => is_string($columns[$column] ?? null) && $columns[$column] !== '' ? $columns[$column] : $column,
				self::COLUMNS,
			),
		);
	}

	#[Override]
	function open(string $path, string $name): bool {
		return true;
	}

	#[Override]
	function close(): bool {
		return true;
	}

	#[Override]
	function read(string $id): string|false {
		$row = $this->connection->fetchOne(
			sprintf(
				'SELECT %s FROM %s WHERE %s = ? AND %s + %d >= ?',
				$this->column('data'),
				$this->table(),
				$this->column('id'),
				$this->column('last_activity'),
				$this->maxLifetime(),
			),
			Enum::FETCH_NUM,
			[$id, time()],
			[Column::BIND_PARAM_STR, Column::BIND_PARAM_INT],
		);
		return $row ? (string) $row[0] : '';
	}

	#[Override]
	function write(string $id, string $data): bool {
		$userId    = $_SESSION['user_id'] ?? null;
		$ipAddress = $this->server('REMOTE_ADDR');
		$userAgent = $this->server('HTTP_USER_AGENT');
		if ($this->exists($id)) {
			return $this->connection->execute(
				sprintf(
					'UPDATE %s SET %s = ?, %s = ?, %s = ?, %s = ?, %s = ? WHERE %s = ?',
					$this->table(),
					$this->column('user_id'),
					$this->column('ip_address'),
					$this->column('user_agent'),
					$this->column('data'),
					$this->column('last_activity'),
					$this->column('id'),
				),
				[$userId, $ipAddress, $userAgent, $data, time(), $id],
			);
		}
		return $this->connection->execute(
			sprintf(
				'INSERT INTO %s (%s, %s, %s, %s, %s, %s) VALUES (?, ?, ?, ?, ?, ?)',
				$this->table(),
				...array_map($this->column(...), self::COLUMNS),
			),
			[$id, $userId, $ipAddress, $userAgent, $data, time()],
		);
	}

	#[Override]
	function destroy(string $id): bool {
		return $this->connection->execute(
			sprintf('DELETE FROM %s WHERE %s = ?', $this->table(), $this->column('id')),
			[$id],
		);
	}

	#[Override]
	function gc(int $maxLifetime): int|false {
		$result = $this->connection->execute(
			sprintf('DELETE FROM %s WHERE %s + %d < ?', $this->table(), $this->column('last_activity'), $maxLifetime),
			[time()],
			[Column::BIND_PARAM_INT],
		);
		return $result ? $this->connection->affectedRows() : false;
	}

	/**
	 * Generates IDs in the same format PHP's files handler uses
	 * (session.sid_length/session.sid_bits_per_character defaults: 32 hex chars).
	 */
	#[Override]
	function create_sid(): string {
		return bin2hex(random_bytes(16));
	}

	/**
	 * Strict mode: only accept IDs that belong to a live session row.
	 */
	#[Override]
	function validateId(string $id): bool {
		return (bool) $this->connection->fetchOne(
			sprintf(
				'SELECT COUNT(1) FROM %s WHERE %s = ? AND %s + %d >= ?',
				$this->table(),
				$this->column('id'),
				$this->column('last_activity'),
				$this->maxLifetime(),
			),
			Enum::FETCH_NUM,
			[$id, time()],
			[Column::BIND_PARAM_STR, Column::BIND_PARAM_INT],
		)[0];
	}

	/**
	 * Called instead of write() by session.lazy_write when the data did not change.
	 */
	#[Override]
	function updateTimestamp(string $id, string $data): bool {
		if (!$this->exists($id)) {
			return $this->write($id, $data);
		}
		return $this->connection->execute(
			sprintf('UPDATE %s SET %s = ? WHERE %s = ?', $this->table(), $this->column('last_activity'), $this->column('id')),
			[time(), $id],
			[Column::BIND_PARAM_INT, Column::BIND_PARAM_STR],
		);
	}

	private function exists(string $id): bool {
		return (bool) $this->connection->fetchColumn(
			sprintf('SELECT COUNT(1) FROM %s WHERE %s = ?', $this->table(), $this->column('id')),
			[$id],
		);
	}

	private function maxLifetime(): int {
		return (int) ini_get('session.gc_maxlifetime');
	}

	private function table(): string {
		return $this->connection->escapeIdentifier($this->table);
	}

	private function column(string $name): string {
		return $this->connection->escapeIdentifier($this->columns[$name]);
	}

	private function server(string $key): ?string {
		return is_string($value = $_SERVER[$key] ?? null) ? $value : null;
	}
}
