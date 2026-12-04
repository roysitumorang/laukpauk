<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/products/{{ product.id }}/update?next={{ next }}">Update Produk #{{ product.id }}</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/products">Daftar Produk</a></li>
			<li class="breadcrumb-item active" aria-current="page">Update Produk #{{ product.id}}</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Update Produk #{{ product.id }}</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_product', ['activeTab': activeTab, 'product': product]) }}
		<div class="tab-content">
			<div id="product" class="tab-pane active">
				{{ partial('partials/form_product', ['action': '/admin/products/' ~ product.id ~ '/update?next=' ~ next]) }}
			</div>
		</div>
	</div>
	</div>
</div>
