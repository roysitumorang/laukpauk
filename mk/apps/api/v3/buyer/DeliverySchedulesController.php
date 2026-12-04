<?php

namespace Application\Api\V3\Buyer;

use DateInterval;
use DatePeriod;
use DateTime;
use IntlDateFormatter;
use Phalcon\Db\Enum as Db;

class DeliverySchedulesController extends ControllerBase {
	private $_dayFormatter;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->_dayFormatter = new IntlDateFormatter(
			'id_ID',
			IntlDateFormatter::FULL,
			IntlDateFormatter::NONE,
			$this->currentDatetime->getTimezone(),
			IntlDateFormatter::GREGORIAN,
			'EEEE'
		);
	}

	function indexAction() {
		try {
			$merchantIds = array_filter(is_array($this->_server->merchant_ids ?? null) ? $this->_server->merchant_ids : []);
			$query       = sprintf(<<<QUERY
				SELECT
					COUNT(DISTINCT a.id)
				FROM
					users a
					JOIN roles b ON a.role_id = b.id
					JOIN coverage_area c ON a.id = c.user_id
					JOIN user_product d ON a.id = d.user_id
					JOIN products e ON d.product_id = e.id
				WHERE
					a.status = 1 AND
					b.name = 'Merchant' AND
					c.village_id = {$this->_currentUser->village->id} AND
					a.id IN(%s)
QUERY
			, implode(',', $merchantIds));
			if (!$merchantIds || count($merchantIds) != $this->db->fetchColumn($query)) {
				throw new \Exception('Maaf, Supplier tidak ditemukan.');
			}
			$deliveryDates    = [];
			$deliveryHours    = [];
			$allDeliveryDates = [];
			$currentHour      = $this->currentDatetime->format('G');
			$minimumHour      = $currentHour + ($currentHour < 16 && $this->currentDatetime->format('i') > 29 ? 2 : 1);
			$today            = lcfirst($this->currentDatetime->format('l'));
			$tomorrow         = lcfirst($this->currentDatetime->modify('+1 day')->format('l'));
			$availableDays    = [];
			foreach (new DatePeriod($this->currentDatetime, new DateInterval('P1D'), 1) as $i => $date) {
				$day                 = ($i ? 'Besok' : 'Hari Ini') . ' / ' . $this->_dateFormatter->format($date);
				$availableDays[$day] = $date;
				$deliveryHours[$day] = [];
			}
			$result = $this->db->query(strtr($query, ['COUNT(DISTINCT a.id)' => "a.id, a.open_on_{$today} AS open_today, a.open_on_{$tomorrow} AS open_tomorrow, a.business_opening_hour, a.business_closing_hour, a.delivery_hours"]) . ' GROUP BY a.id');
			$result->setFetchMode(Db::FETCH_OBJ);
			while ($merchant = $result->fetch()) {
				$merchantDeliveryDates = [];
				$merchantDeliveryHours = $merchant->delivery_hours
							? explode(',', $merchant->delivery_hours)
							: range($merchant->business_opening_hour, $merchant->business_closing_hour);
				foreach ($availableDays as $label => $day) {
					if (($day == $this->currentDatetime && (!$merchant->open_today || $currentHour >= max($merchantDeliveryHours))) ||
						($day > $this->currentDatetime && !$merchant->open_tomorrow)) {
						$deliveryHours[$label][] = [];
						continue;
					}
					$merchantDeliveryDates[] = $label;
					$deliveryHours[$label][] = $day == $this->currentDatetime
								? array_values(array_filter($merchantDeliveryHours, fn($hour) => $hour >= $minimumHour))
								: $merchantDeliveryHours;
				}
				$allDeliveryDates[] = $merchantDeliveryDates;
			}
			if (!$allDeliveryDates) {
				$filteredDeliveryDates = [];
			} else if (count($allDeliveryDates) === 1) {
				$filteredDeliveryDates = $allDeliveryDates[0];
			} else {
				$filteredDeliveryDates = array_values(array_intersect(...$allDeliveryDates));
			}
			if (!$filteredDeliveryDates) {
				throw new \Exception('Maaf, Supplier tutup.');
			} else {
				foreach ($availableDays as $label => $day) {
					if (!in_array($label, $filteredDeliveryDates)) {
						continue;
					}
					$currentDeliveryHours                 = $deliveryHours[$label];
					$deliveryDates[$day->format('Y-m-d')] = [
						'label' => $label,
						'hours' => count($currentDeliveryHours) > 1 ? array_values(array_intersect(...$currentDeliveryHours)) : $currentDeliveryHours[0],
					];
				}
				$this->_response['status']                 = 1;
				$this->_response['data']['delivery_dates'] = $deliveryDates;
			}
		} catch (\Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	function checkAction() {
		try {
			$merchantIds = array_filter(is_array($this->_server->merchant_ids ?? null) ? $this->_server->merchant_ids : []);
			$query       = sprintf(<<<QUERY
				SELECT
					COUNT(DISTINCT a.id)
				FROM
					users a
					JOIN roles b ON a.role_id = b.id
					JOIN coverage_area c ON a.id = c.user_id
					JOIN user_product d ON a.id = d.user_id
					JOIN products e ON d.product_id = e.id
				WHERE
					a.status = 1 AND
					b.name = 'Merchant' AND
					c.village_id = {$this->_currentUser->village->id} AND
					a.id IN(%s)
QUERY
			, implode(',', $merchantIds));
			if (!$merchantIds || count($merchantIds) != $this->db->fetchColumn($query)) {
				throw new \Exception('Maaf, Supplier tidak ditemukan.');
			}
			$deliveryDate = (string) ($this->_server->delivery->date ?? '');
			$deliveryHour = filter_var($this->_server->delivery->hour ?? null, FILTER_VALIDATE_INT);
			try {
				$deliverySchedule = new DateTime($deliveryDate, $this->currentDatetime->getTimezone());
				if ($deliverySchedule < $this->currentDatetime->setTime(0, 0) || $deliverySchedule > $this->currentDatetime->modify('+1 day')->setTime(23, 59, 59)) {
					throw new \Exception;
				}
			} catch (\Exception $e) {
				throw new \Exception('Tanggal tidak valid!');
			}
			if (!$deliveryHour || $deliveryHour < 0 || $deliveryHour > 23) {
				throw new \Exception('Jam tidak valid!');
			}
			$currentHour = $this->currentDatetime->format('G');
			$minimumHour = $currentHour + ($currentHour < 16 && $this->currentDatetime->format('i') > 29 ? 2 : 1);
			$today       = lcfirst($this->currentDatetime->format('l'));
			$tomorrow    = lcfirst($this->currentDatetime->modify('+1 day')->format('l'));
			$result      = $this->db->query(strtr($query, ['COUNT(DISTINCT a.id)' => "a.id, a.company, a.open_on_{$today} AS open_today, a.open_on_{$tomorrow} AS open_tomorrow, a.business_opening_hour, a.business_closing_hour, a.delivery_hours"]) . ' GROUP BY a.id');

			$result->setFetchMode(Db::FETCH_OBJ);
			while ($item = $result->fetch()) {
				if (($deliverySchedule->format('Y-m-d') === $this->currentDatetime->format('Y-m-d') && !$item->open_today) ||
					($deliverySchedule > $this->currentDatetime && !$item->open_tomorrow)) {
					throw new \Exception("{$item->company} tutup pada tanggal tersebut, silahkan ganti tanggal atau hapus pesanan dari supplier tersebut!");
				}
				$deliveryHours = $item->delivery_hours
						? explode(',', $item->delivery_hours)
						: range($item->business_opening_hour, $item->business_closing_hour);
				if (($deliverySchedule->format('Y-m-d') === $this->currentDatetime->format('Y-m-d') && ($currentHour >= max($deliveryHours) || $deliveryHour < $minimumHour))
					|| !in_array($deliveryHour, $deliveryHours)) {
					throw new \Exception("{$item->company} tidak melayani pengantaran pada jam tersebut, silahkan ganti jam atau hapus pesanan dari supplier tersebut!");
				}
			}
			$this->_response['status'] = 1;
		} catch (\Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}
}