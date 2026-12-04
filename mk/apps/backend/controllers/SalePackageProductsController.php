<?php

namespace Application\Backend\Controllers;

use Application\Models\{Role, SalePackage, SalePackageProduct, User};

class SalePackageProductsController extends ControllerBase {
	private $_user, $_salePackage;

	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		if (!($userId = $this->dispatcher->getParam('user_id', 'int')) ||
			!($this->_user = User::findFirst(['id = ?0 AND roleId = ?1', 'bind' => [$userId, Role::MERCHANT]]))) {
			$this->flashSession->error('Member tidak ditemukan!');
			$this->response->redirect('/admin/users');
			$this->response->sendHeaders();
		}
		if (!($salePackageId = $this->dispatcher->getParam('sale_package_id', 'int')) ||
			!($this->_salePackage = SalePackage::findFirst(['id = ?0 AND userId = ?1', 'bind' => [$salePackageId, $this->_user->id]]))) {
			$this->flashSession->error('Paket belanja tidak ditemukan!');
			$this->response->redirect("/admin/users/{$this->_user->id}/sale_packages");
			$this->response->sendHeaders();
		}
	}

	function createAction() {
		$salePackageProduct = new SalePackageProduct(['salePackageId' => $this->_salePackage->id]);
		$salePackageProduct->assignColumns($this->request->getPost('new_product'), ['userProductId', 'quantity']);
		if ($salePackageProduct->validation() && $salePackageProduct->create()) {
			$this->flashSession->success('Penambahan paket belanja berhasil!');
			return $this->response->redirect("/admin/users/{$this->_user->id}/sale_packages/{$this->_salePackage->id}/update");
		}
		foreach ($salePackageProduct->getMessages() as $error) {
			$this->flashSession->error($error);
		}
		$this->dispatcher->forward(['controller' => 'SalePackages', 'action' => 'update']);
	}

	function updateAction() {
		foreach (SalePackageProduct::findBySalePackageId($this->_salePackage->id) as $product) {
			$product->assign(['quantity' => $this->request->getPost('product')[$product->id]['quantity']])->update();
		}
		$this->flashSession->success('Update paket belanja berhasil!');
		return $this->response->redirect("/admin/users/{$this->_user->id}/sale_packages/{$this->_salePackage->id}/update");
	}

	function deleteAction($id) {
		$salePackageProduct = SalePackageProduct::findFirst(['id = ?0 AND salePackageId = ?1', 'bind' => [$id, $this->_salePackage->id]]);
		if (!$salePackageProduct) {
			$this->flashSession->error('Paket belanja tidak ditemukan!');
		} else {
			$salePackageProduct->delete();
			$this->flashSession->success('Paket belanja berhasil dihapus!');
		}
		return $this->response->redirect("/admin/users/{$this->_user->id}/sale_packages/{$this->_salePackage->id}/update");
	}
}