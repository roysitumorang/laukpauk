<?php

namespace Application\Backend\Controllers;

use Application\Models\{City, CoverageArea, Province, Subdistrict, User, Village};
use Phalcon\Paginator\Adapter\QueryBuilder;

class CoverageAreasController extends ControllerBase {
	private $_user, $_page, $_indexRoute;

	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		if (!$this->_user = User::findFirst(['id = ?0 AND roleId = 3', 'bind' => [$this->dispatcher->getParam('user_id', 'int')]])) {
			$this->flashSession->error('Merchant tidak ditemukan');
			$this->response->redirect('/admin/users');
			$this->response->send();
			return false;
		}
		$this->_page       = $this->dispatcher->getParam('page', 'int', 1);
		$this->_indexRoute = "/admin/users/{$this->_user->id}/coverage_areas" . ($this->_page > 1 ? '/index/page:' . $this->_page : '');

	}

	function indexAction() {
		$this->_render(new CoverageArea);
	}

	function createAction() {
		$coverageArea = new CoverageArea;
		if ($this->request->isPost()) {
			$coverageArea->userId    = $this->_user->id;
			$coverageArea->villageId = Village::findFirstById($this->request->getPost('village_id', 'int'))->id;
			$coverageArea->setShippingCost($this->request->getPost('shipping_cost', 'int', 0));
			if ($coverageArea->validation() && $coverageArea->create()) {
				$coverageArea = new CoverageArea;
				$this->flashSession->success('Penambahan area operasional berhasil!');
			} else {
				foreach ($coverageArea->getMessages() as $error) {
					$this->flashSession->error($error);
				}
			}
		}
		$this->_render($coverageArea);
	}

	function updateAction() {
		if ($this->request->isPost() && ($shippingCosts = $this->request->getPost('shipping_cost'))) {
			$coverageAreas = CoverageArea::find(['userId = ?0 AND id IN({ids:array})', 'bind' => [$this->_user->id, 'ids' => array_keys($shippingCosts)]]);
			foreach ($coverageAreas as $coverageArea) {
				$coverageArea->setShippingCost($shippingCosts[$coverageArea->id]);
				$coverageArea->update();
			}
			$this->flashSession->success('Update area operasional berhasil!');
			return $this->response->redirect($this->_indexRoute);
		}
		$this->_render(new CoverageArea);
	}

	function deleteAction($id) {
		if (!$coverageArea = CoverageArea::findFirst(['userId = ?0 AND villageId = ?1', 'bind' => [$this->_user->id, $id]])) {
			$this->flashSession->error('Area operasional tidak ditemukan');
		} else {
			$coverageArea->delete();
			$this->flashSession->success('Area operasional berhasil dihapus');
		}
		return $this->response->redirect($this->_indexRoute);
	}

	function citiesAction($provinceId) {
		$cities = [];
		$result = City::find(['provinceId = ?0 AND EXISTS(SELECT 1 FROM [Application\Models\Subdistrict] JOIN [Application\Models\Village] ON [Application\Models\Subdistrict].id = [Application\Models\Village].subdistrictId WHERE [Application\Models\Subdistrict].cityId = [Application\Models\City].id AND NOT EXISTS(SELECT 1 FROM [Application\Models\CoverageArea] WHERE [Application\Models\CoverageArea].villageId = [Application\Models\Village].id AND [Application\Models\CoverageArea].userId = ?1))', 'bind' => [$provinceId, $this->_user->id], 'columns' => 'id, type, name', 'order' => 'type, name']);
		foreach ($result as $city) {
			$cities[] = [
				'id'   => $city->id,
				'name' => $city->type . ' ' . $city->name,
			];
		}
		$this->response->setJsonContent($cities);
		return $this->response;
	}

	function subdistrictsAction($cityId) {
		$subdistricts = [];
		$result       = Subdistrict::find(['cityId = ?0 AND EXISTS(SELECT 1 FROM [Application\Models\Village] WHERE [Application\Models\Village].subdistrictId = [Application\Models\Subdistrict].id AND NOT EXISTS(SELECT 1 FROM [Application\Models\CoverageArea] WHERE [Application\Models\CoverageArea].villageId = [Application\Models\Village].id AND [Application\Models\CoverageArea].userId = ?1))', 'bind' => [$cityId, $this->_user->id], 'columns' => 'id, name', 'order' => 'name']);
		foreach ($result as $subdistrict) {
			$subdistricts[] = $subdistrict;
		}
		$this->response->setJsonContent($subdistricts);
		return $this->response;
	}

	function villagesAction($subdistrictId) {
		$villages = [];
		$result   = Village::find(['subdistrictId = ?0 AND NOT EXISTS(SELECT 1 FROM [Application\Models\CoverageArea] WHERE [Application\Models\CoverageArea].villageId = [Application\Models\Village].id AND [Application\Models\CoverageArea].userId = ?1)', 'bind' => [$subdistrictId, $this->_user->id], 'columns' => 'id, name', 'order' => 'name']);
		foreach ($result as $village) {
			$villages[] = $village;
		}
		$this->response->setJsonContent($villages);
		return $this->response;
	}

	private function _render(CoverageArea $coverageArea) {
		$coverageAreas = [];
		$provinceId    = $this->request->getPost('province_id', 'int');
		$cityId        = $this->request->getPost('city_id', 'int');
		$subdistrictId = $this->request->getPost('subdistrict_id', 'int');
		$provinces     = Province::find(['EXISTS(SELECT 1 FROM [Application\Models\City] JOIN [Application\Models\Subdistrict] ON [Application\Models\City].id = [Application\Models\Subdistrict].cityId JOIN [Application\Models\Village] ON [Application\Models\Subdistrict].id = [Application\Models\Village].subdistrictId WHERE [Application\Models\City].provinceId = [Application\Models\Province].id AND NOT EXISTS(SELECT 1 FROM [Application\Models\CoverageArea] WHERE [Application\Models\CoverageArea].villageId = [Application\Models\Village].id AND [Application\Models\CoverageArea].userId = ?0))', 'bind' => [$this->_user->id], 'columns' => 'id, name', 'order' => 'name']);
		$cities        = [];
		$subdistricts  = [];
		$villages      = [];
		$limit         = $this->config->perPage;
		$offset        = ($this->_page - 1) * $limit;
		$builder       = $this->modelsManager->createBuilder()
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
			->where('e.userId = ' . $this->_user->id)
			->orderBy('provinceName, cityName, subdistrictName, villageName');
		$pagination = new QueryBuilder([
			'builder' => $builder,
			'limit'   => $limit,
			'page'    => $this->_page,
		])->paginate();
		foreach ($pagination->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$coverageAreas[] = $item;
		}
		if ($provinceId) {
			$result = City::find(['provinceId = ?0 AND EXISTS(SELECT 1 FROM [Application\Models\Subdistrict] JOIN [Application\Models\Village] ON [Application\Models\Subdistrict].id = [Application\Models\Village].subdistrictId WHERE [Application\Models\Subdistrict].cityId = [Application\Models\City].id AND NOT EXISTS(SELECT 1 FROM [Application\Models\CoverageArea] WHERE [Application\Models\CoverageArea].villageId = [Application\Models\Village].id AND [Application\Models\CoverageArea].userId = ?1))', 'bind' => [$provinceId, $this->_user->id], 'columns' => 'id, type, name', 'order' => 'type, name']);
			foreach ($result as $city) {
				$cities[$city->id] = $city->type . ' ' . $city->name;
			}
		}
		if ($cityId) {
			$result = Subdistrict::find(['cityId = ?0 AND EXISTS(SELECT 1 FROM [Application\Models\Village] WHERE [Application\Models\Village].subdistrictId = [Application\Models\Subdistrict].id AND NOT EXISTS(SELECT 1 FROM [Application\Models\CoverageArea] WHERE [Application\Models\CoverageArea].villageId = [Application\Models\Village].id AND [Application\Models\CoverageArea].userId = ?1))', 'bind' => [$cityId, $this->_user->id], 'columns' => 'id, name', 'order' => 'name']);
			foreach ($result as $subdistrict) {
				$subdistricts[$subdistrict->id] = $subdistrict->name;
			}
		}
		if ($subdistrictId) {
			$result = Village::find(['subdistrictId = ?0 AND NOT EXISTS(SELECT 1 FROM [Application\Models\CoverageArea] WHERE [Application\Models\CoverageArea].villageId = [Application\Models\Village].id AND [Application\Models\CoverageArea].userId = ?1)', 'bind' => [$subdistrictId, $this->_user->id], 'columns' => 'id, name', 'order' => 'name']);
			foreach ($result as $village) {
				$villages[$village->id] = $village->name;
			}
		}
		$this->view->setVars([
			'menu'          => $this->_menu('Members'),
			'pages'         => $this->_setPaginationRange($pagination),
			'pagination'    => $pagination,
			'user'          => $this->_user,
			'coverageAreas' => $coverageAreas,
			'provinces'     => $provinces,
			'cities'        => $cities,
			'subdistricts'  => $subdistricts,
			'villages'      => $villages,
			'coverageArea'  => $coverageArea,
			'provinceId'    => $provinceId,
			'cityId'        => $cityId,
			'subdistrictId' => $subdistrictId,
		]);
	}
}
