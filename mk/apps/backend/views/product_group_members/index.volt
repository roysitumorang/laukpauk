<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/product_groups">Daftar Produk</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/product_groups">Group Produk</a></li>
			<li class="breadcrumb-item active" aria-current="page">Daftar Produk</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Daftar Produk</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_product_group', ['expand': 'index']) }}
		<div class="tab-content">
			<div id="group" class="tab-pane active">
				{{ flashSession.output() }}
				<form method="GET" action="/admin/product_group_members/index" id="search">
					<div class="mb-3">
						<strong>Group Produk</strong>
						<select class="form-select" name="product_group_id">
							{% for item in productGroups %}
								<option value="{{ item.id }}"{% if item.id == productGroup.id %} selected{% endif %}>{{ item.name }} ({{ item.total_products }})</option>
							{% endfor %}
						</select>
						<br>
						<br>
						<strong>Kategori Produk</strong>
						<select class="form-select" name="product_category_id">
							<option value="">Semua Kategori</option>
							{% for item in productCategories %}
								<option value="{{ item.id }}"{% if item.id == productCategoryId %} selected{% endif %}>{{ item.name }} ({{ item.total_products }})</option>
							{% endfor %}
						</select>
						<strong>Nama Produk</strong>
						<input class="form-control" type="text" name="keyword" value="{{ keyword }}" placeholder="Nama produk">
						<button type="submit" class="btn btn-primary btn-sm"><i class="fa-solid fa-magnifying-glass"></i> Cari</button>
						<a type="button" href="/admin/product_group_members/create/product_group_id:{{ productGroup.id }}" class="btn btn-primary btn-sm"><i class="fa-solid fa-plus"></i> Tambah Produk Ke Group</button>
					</div>
				</form>
				{% if count(products) %}
					<div class="card">
						<div class="card-body">
							<form method="POST" action="/admin/product_group_members/truncate/product_group_id:{{ productGroup.id }}" onsubmit="return confirm('Hapus semua produk dari group ?')">
								<strong>Total Produk : {{ page.totalItems | number_format }}</strong>
								<button type="submit" class="btn btn-danger btn-sm"><i class="fa-regular fa-trash-can"></i> Hapus semua produk</button>
							</form>
						</div>
					</div>
					<div class="row">
					{% for product in products %}
						<div class="col-md-3 card">
							<div class="card-body text-center">
								<img src="/assets/image/{% if product.picture %}{{ product.thumbnails[0] }}{% else %}no_picture_120.png{% endif %}" width="150" height="150">
								<br>
								<strong>{{ product.name }}<br>({{ product.stockUnit }})</strong><br>
								<form method="POST" action="/admin/product_group_members/delete/product_group_id:{{ productGroup.id }}/product_id:{{ product.id }}" onsubmit="return confirm('Hapus produk ini dari group ?')">
									<button type="submit" class="btn btn-danger btn-sm"><i class="fa-regular fa-trash-can"></i></button>
									{% if !product.published %} <span class="text-danger"><i class="fa-solid fa-eye-slash"></i></span>{% endif %}
								</form>
							</div>
						</div>
					{% endfor %}
					</div>
				{% else %}
					<div class="card">
						<div class="card-body">Tidak ada produk dalam group</div>
					</div>
				{% endif %}
				{% if page.last > 1 %}
					<nav aria-label="Halaman">
						<ul class="pagination pagination-sm flex-wrap mb-0">
							{% for i in pages %}
							{% if i == page.current %}
							<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
							{% else %}
							<li class="page-item"><a class="page-link" href="/admin/product_group_members/index/product_group_id:{{ productGroup.id }}{% if productCategoryId %}/product_category_id:{{ productCategoryId }}{% endif %}{% if keyword %}/keyword:{{ keyword }}{% endif %}/page:{{ i }}">{{ i }}</a></li>
							{% endif %}
							{% endfor %}
						</ul>
					</nav>
				{% endif %}
			</div>
		</div>
	</div>
	</div>
</div>
<script>
	let search = document.getElementById('search'), url = search.action, replacement = {' ': '+', ':': '', '\/': ''};
	search.addEventListener('submit', event => {
		event.preventDefault();
		url += '/product_group_id:' + search.product_group_id.value;
		if (search.product_category_id.value) {
			url += '/product_category_id:' + search.product_category_id.value;
		}
		if (search.keyword.value) {
			url += '/keyword:' + search.keyword.value.trim().replace(/ |:|\//g, match => {
				return replacement[match];
			});
		}
		location.href = url;
	}, false);
</script>
