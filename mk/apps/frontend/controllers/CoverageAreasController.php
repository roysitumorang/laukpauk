<?php

namespace Application\Frontend\Controllers;

use Application\Models\City;
use Application\Models\Province;
use Application\Models\Subdistrict;
use Application\Models\Village;
use Application\Models\CoverageArea;
use Phalcon\Db\Enum as Db;
use Phalcon\Paginator\Adapter\QueryBuilder;

class CoverageAreasController extends ControllerBase {
	function indexAction() {
		$this->_render(new CoverageArea);
	}

	function createAction() {
		$coverageArea = new CoverageArea;
		if ($this->request->isPost()) {
			$coverageArea->userId    = $this->currentUser->id;
			$coverageArea->villageId = Village::findFirstById($this->request->getPost('village_id', 'int'))->id;
			$coverageArea->setShippingCost($this->request->getPost('shipping_cost'));
			if ($coverageArea->validation() && $coverageArea->create()) {
				$this->flashSession->success('Penambahan area operasional berhasil!');
				return $this->response->redirect('/coverage_areas');
			}
			foreach ($coverageArea->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_render($coverageArea);
		$this->view->render('coverage_areas', 'index');
	}

	function updateAction() {
		$page = $this->dispatcher->getParam('page', 'int') ?: 1;
		if ($this->request->isPost()) {
			$input = filter_input_array(INPUT_POST, [
				'id'            => ['filter' => FILTER_VALIDATE_INT, 'flags' => FILTER_REQUIRE_ARRAY],
				'shipping_cost' => ['filter' => FILTER_VALIDATE_INT, 'flags' => FILTER_REQUIRE_ARRAY],
			]);
			foreach ($input['id'] as $k => $id) {
				$coverageArea = CoverageArea::findFirst(['userId = ?0 AND id = ?1', 'bind' => [$this->currentUser->id, $id]]);
				if ($coverageArea) {
					$coverageArea->setShippingCost($input['shipping_cost'][$k]);
					$coverageArea->update();
				}
			}
			$this->flashSession->success('Update area operasional berhasil!');
			return $this->response->redirect('/coverage_areas' . ($page > 1 ? '/index/page:' . $page : ''));
		}
		$this->_render(null);
	}


	function deleteAction($id) {
		$page = $this->request->get('page', 'int') ?: 1;
		if ($this->request->isPost()) {
			if (!($coverageArea = CoverageArea::findFirst(['userId = ?0 AND villageId = ?1', 'bind' => [$this->currentUser->id, $id]]))) {
				$this->flashSession->error('Area operasional tidak ditemukan');
			} else {
				$coverageArea->delete();
				$this->flashSession->success('Area operasional berhasil dihapus');
			}
		}
		return $this->response->redirect('/coverage_areas' . ($page > 1 ? '/index/page:' . $page : ''));
	}

	private function _render(?CoverageArea $coverageArea = null) {
		$limit        = $this->config->perPage;
		$currentPage  = $this->dispatcher->getParam('page', 'int') ?: 1;
		$offset       = ($currentPage - 1) * $limit;
		$provinces    = [];
		$cities       = [];
		$subdistricts = [];
		$villages     = [];
		$result       = $this->db->query(<<<QUERY
			SELECT
				a.id AS province_id,
				a.name AS province_name,
				b.id AS city_id,
				CONCAT_WS(' ', b.type, b.name) AS city_name,
				c.id AS subdistrict_id,
				c.name AS subdistrict_name,
				d.id AS village_id,
				d.name AS village_name
			FROM provinces a
			JOIN cities b ON a.id = b.province_id
			JOIN subdistricts c ON b.id = c.city_id
			JOIN villages d ON c.id = d.subdistrict_id
			WHERE
				b.id = {$this->currentUser->village->subdistrict->city->id} AND
				NOT EXISTS(SELECT 1 FROM coverage_area e WHERE e.village_id = d.id AND e.user_id = {$this->currentUser->id})
			ORDER BY province_name, city_name, subdistrict_name, village_name
QUERY
		);
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			$provinces[$row->province_id] = $row->province_name;
			$cities[$row->province_id] ??= [];
			$cities[$row->province_id][$row->city_id] ??= $row->city_name;
			$subdistricts[$row->city_id] ??= [];
			$subdistricts[$row->city_id][$row->subdistrict_id] ??= $row->subdistrict_name;
			$villages[$row->subdistrict_id] ??= [];
			$villages[$row->subdistrict_id][$row->village_id] ??= $row->village_name;
		}
		// every village of the merchant's city may already be covered
		$currentProvinceId    = array_key_first($provinces);
		$currentCities        = $currentProvinceId === null ? [] : $cities[$currentProvinceId];
		$currentCityId        = array_key_first($currentCities);
		$currentSubdistricts  = $currentCityId === null ? [] : $subdistricts[$currentCityId];
		$currentSubdistrictId = array_key_first($currentSubdistricts);
		$currentVillages      = $currentSubdistrictId === null ? [] : $villages[$currentSubdistrictId];
		$coverageAreas        = [];
		$builder              = $this->modelsManager->createBuilder()
			->columns([
				'e.id',
				'provinceId'      => 'a.id',
				'provinceName'    => 'a.name',
				'cityId'          => 'b.id',
				'cityName'        => "CONCAT_WS(' ', b.type, b.name)",
				'subdistrictId'   => 'c.id',
				'subdistrictName' => 'c.name',
				'villageId'       => 'd.id',
				'villageName'     => 'd.name',
				'e.shippingCost',
			])
			->from(['a' => Province::class])
			->join(City::class, 'a.id = b.provinceId', 'b')
			->join(Subdistrict::class, 'b.id = c.cityId', 'c')
			->join(Village::class, 'c.id = d.subdistrictId', 'd')
			->join(CoverageArea::class, 'd.id = e.villageId', 'e')
			->where('e.userId = ' . $this->currentUser->id)
			->orderBy('provinceName, cityName, subdistrictName, villageName');
		$paginator = new QueryBuilder([
			'builder' => $builder,
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page  = $paginator->paginate();
		$pages = $this->_setPaginationRange($page);
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$coverageAreas[] = $item;
		}
		$this->view->menu                = $this->_menu('Members');
		$this->view->pages               = $pages;
		$this->view->page                = $page;
		$this->view->coverageAreas       = $coverageAreas;
		$this->view->provinces           = $provinces;
		$this->view->cities              = $cities;
		$this->view->subdistricts        = $subdistricts;
		$this->view->villages            = $villages;
		$this->view->currentCities       = $currentCities;
		$this->view->currentSubdistricts = $currentSubdistricts;
		$this->view->currentVillages     = $currentVillages;
		if ($coverageArea) {
			$this->view->coverageArea = $coverageArea;
		}
	}
}
