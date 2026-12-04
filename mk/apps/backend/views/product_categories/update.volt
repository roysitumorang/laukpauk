<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/product_categories/{{ category.id }}/update">Edit Kategori Produk</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/product_categories">Daftar Kategori Produk</a></li>
			<li class="breadcrumb-item active" aria-current="page">Edit</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Edit Kategori Produk</h2>
</div>
<div class="card-body">
		{{ partial('partials/form_product_category', ['action': '/admin/product_categories/' ~ category.id ~ '/update', 'category': category]) }}
</div>
</div>
