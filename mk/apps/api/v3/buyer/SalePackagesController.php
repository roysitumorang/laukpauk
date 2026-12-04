<?php

namespace Application\Api\V3\Buyer;

use Ds\Set;
use Phalcon\Db\Enum as Db;

class SalePackagesController extends ControllerBase {
	function indexAction() {
		$currentPage  = $this->dispatcher->getParam('page', 'int', 1);
		$searchQuery  = $this->dispatcher->getParam('keyword', 'string') ?: null;
		$limit        = 10;
		$params       = [];
		$salePackages = [];
		$merchantIds  = new Set;
		$merchants    = [];
		$stopWords    = preg_split('/,/', $this->db->fetchColumn("SELECT value FROM settings WHERE name = 'stop_words'"), -1, PREG_SPLIT_NO_EMPTY);
		$keywords     = '';
		if ($searchQuery) {
			$words = array_values(array_diff(preg_split('/ /', strtolower($searchQuery), -1, PREG_SPLIT_NO_EMPTY), $stopWords));
			foreach ($words as $i => $word) {
				$keywords .= ($i > 0 ? ' & ' : '') . $word . ':*';
			}
		}
		$query = <<<QUERY
			SELECT
				COUNT(DISTINCT a.id)
			FROM
				sale_packages a
				JOIN coverage_area b USING(user_id)
				LEFT JOIN sale_package_product c ON a.id = c.sale_package_id
				LEFT JOIN user_product d ON c.user_product_id = d.id
				LEFT JOIN products e ON d.product_id = e.id
			WHERE
				b.village_id = {$this->_currentUser->village->id} AND
				a.published = '1'
QUERY;
		if ($searchQuery) {
			if ($this->db->fetchColumn("SELECT COUNT(1) FROM sale_packages a JOIN coverage_area b USING(user_id) WHERE b.village_id = {$this->_currentUser->village->id} AND a.published = '1' AND a.name = ?", [$searchQuery])) {
				$query    .= ' AND a.name = ?';
				$params[]  = $searchQuery;
			} else if ($keywords) {
				$query .= " AND a.keywords @@ TO_TSQUERY('{$keywords}')";
			}
		}
		$totalProducts = $this->db->fetchColumn($query, $params);
		$totalPages    = ceil($totalProducts / $limit);
		$offset        = ($currentPage - 1) * $limit;
		$result        = $this->db->query(strtr($query, ['COUNT(DISTINCT a.id)' => <<<QUERY
			a.id,
			a.user_id,
			a.name,
			a.price,
			a.stock,
			a.picture,
			TS_RANK(a.keywords, TO_TSQUERY('{$keywords}')) AS relevancy,
			STRING_AGG(e.name || ' (' || e.stock_unit || ') x ' || c.quantity, ',') AS products
QUERY
		]) . " GROUP BY a.id ORDER BY relevancy DESC, a.name LIMIT {$limit} OFFSET {$offset}", $params);
		$pictureRootUrl = $this->request->getScheme() . '://' . $this->request->getHttpHost() . '/assets/image/';
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			$merchantIds->contains($row->user_id) || $merchantIds->add($row->user_id);
			if ($row->picture) {
				$row->thumbnail = $pictureRootUrl . strtr($row->picture, ['.jpg' => '120.jpg']);
				$row->picture   = $pictureRootUrl . strtr($row->picture, ['.jpg' => '300.jpg']);
			} else {
				unset($row->picture);
			}
			$row->products = explode(',', (string) $row->products);
			unset($row->relevancy);
			$salePackages[] = $row;
		}
		if (!$merchantIds->isEmpty()) {
			$today    = lcfirst($this->currentDatetime->format('l'));
			$tomorrow = lcfirst($this->currentDatetime->modify('+1 day')->format('l'));
			$query    = sprintf(<<<QUERY
				SELECT
					DISTINCT
					a.id,
					a.company,
					a.address,
					a.open_on_{$today} AS open_today,
					a.open_on_{$tomorrow} AS open_tomorrow,
					a.business_opening_hour,
					a.business_closing_hour,
					a.delivery_hours,
					a.minimum_purchase,
					c.shipping_cost,
					a.merchant_note
				FROM
					users a
					JOIN roles b ON a.role_id = b.id
					JOIN coverage_area c ON a.id = c.user_id
					JOIN user_product d ON a.id = d.user_id
					JOIN products e ON d.product_id = e.id
					JOIN product_categories f ON e.product_category_id = f.id
				WHERE
					a.status = 1 AND
					b.name = 'Merchant' AND
					c.village_id = {$this->_currentUser->village->id} AND
					a.id IN(%s)
				ORDER BY a.company
QUERY
				, $merchantIds->join(','));
			$result = $this->db->query($query);
			$result->setFetchMode(Db::FETCH_OBJ);
			while ($item = $result->fetch()) {
				$availability = 'Hari ini ';
				if ($item->open_today && $item->business_closing_hour > $this->currentDatetime->format('G')) {
					$availability .= 'buka';
				} else {
					$availability .= 'tutup';
				}
				$availability .= ', besok ';
				if ($item->open_tomorrow) {
					$availability .= 'buka';
				} else {
					$availability .= 'tutup';
				}
				$businessHours = range($item->business_opening_hour, $item->business_closing_hour);
				$hours         = explode(',', (string) $item->delivery_hours);
				if ($hours) {
					foreach ($businessHours as &$hour) {
						if (!in_array($hour, $hours)) {
							$hour = ',';
						} else {
							$hour .= '.00';
						}
					}
				}
				$deliveryHours        = trim(preg_replace(['/\,+/', '/(0)([1-9])/', '/([1-2]?[0-9]\.00)(-[1-2]?[0-9]\.00)+(-[1-2]?[0-9]\.00)/'], [',', '\1-\2', '\1\3'], implode('', $businessHours)), ',');
				$merchants[$item->id] = [
					'id'               => $item->id,
					'company'          => $item->company,
					'address'          => $item->address,
					'availability'     => $availability,
					'delivery_hours'   => $deliveryHours ? $deliveryHours . ' WIB' : '-',
					'minimum_purchase' => $item->minimum_purchase,
					'shipping_cost'    => $item->shipping_cost,
					'merchant_note'    => $item->merchant_note,
				];
			}
		}
		if (!$totalProducts) {
			if ($keywords) {
				$this->_response['message'] = 'Paket belanja tidak ditemukan.';
			} else if (!$totalPages) {
				$this->_response['message'] = 'Paket belanja belum ada.';
			}
		} else {
			$this->_response['status'] = 1;
		}
		$this->_response['data']['sale_packages'] = $salePackages;
		$this->_response['data']['current_hour']  = $this->currentDatetime->format('G');
		$this->_response['data']['merchants']     = $merchants;
		$this->response->setJsonContent($this->_response, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}
}