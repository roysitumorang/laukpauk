<?php

namespace Application\Api\V3\Merchant;

use Application\Models\CoverageArea;
use Exception;
use Phalcon\Db\Enum as Db;

class ShippingCostsController extends ControllerBase {
	function indexAction() {
		$page          = $this->dispatcher->getParam('page', 'int');
		$searchQuery   = $this->dispatcher->getParam('keyword', 'string') ?: null;
		$limit         = 10;
		$keywords      = [];
		$shippingCosts = [];
		$params        = [$this->currentUser->id];
		$query         = <<<QUERY
			SELECT
				COUNT(1)
			FROM
				coverage_area a
				JOIN villages b ON a.village_id = b.id
			WHERE
				a.user_id = ?
QUERY;
		if ($searchQuery) {
			$keywords = preg_split('/ /', strtolower($searchQuery), -1, PREG_SPLIT_NO_EMPTY);
			foreach ($keywords as $keyword) {
				$query    .= ' AND b.name ILIKE ?';
				$params[]  = "%{$keyword}%";
			}
		}
		$totalShippingCosts = $this->db->fetchColumn($query, $params);
		$totalPages         = ceil($totalShippingCosts / $limit);
		$currentPage        = $page > 0 ? $page : 1;
		$offset             = ($currentPage - 1) * $limit;
		$result             = $this->db->query(strtr($query, ['COUNT(1)' => <<<QUERY
			a.id,
			b.name,
			a.shipping_cost
QUERY
		]) . " ORDER BY b.name LIMIT {$limit} OFFSET {$offset}", $params);
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			$shippingCosts[] = $row;
		}
		if (!$totalShippingCosts) {
			if ($keywords) {
				$this->_response['message'] = 'Data tidak ditemukan.';
			} else if (!$totalPages) {
				$this->_response['message'] = 'Data belum ada.';
			}
		} else {
			$this->_response['status'] = 1;
		}
		$this->_response['data']['shipping_costs'] = $shippingCosts;
		$this->response->setJsonContent($this->_response, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	function saveAction() {
		try {
			if (!$this->request->isPost()) {
				throw new Exception('Request tidak valid!');
			}
			foreach ($this->post as $item) {
				$coverageArea = CoverageArea::findFirst(['userId = ?0 AND id = ?1', 'bind' => [$this->currentUser->id, $item->id]]);
				if (!$coverageArea) {
					continue;
				}
				$coverageArea->setShippingCost($item->shipping_cost);
				$coverageArea->update();
			}
			throw new Exception('Update ongkos kirim berhasil!');
		} catch (Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response);
		return $this->response;
	}
}