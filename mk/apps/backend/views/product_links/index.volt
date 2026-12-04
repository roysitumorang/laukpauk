<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/products/{{ product.id }}/links{% if page.current > 1%}/index/page:{{ page.current }}{% endif %}">Produk Terkait</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/products">Daftar Produk</a></li>
			<li class="breadcrumb-item"><a href="/admin/products/{{ product.id }}/update">{{ product.name }} ({{ product.stockUnit }})</a></li>
			<li class="breadcrumb-item active" aria-current="page">Produk Terkait</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Produk Terkait {{ product.name }} ({{ product.stockUnit }})</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_product', ['activeTab': activeTab, 'product': product]) }}
		<div class="tab-content">
			<div id="accessors" class="tab-pane active">
				{{ flashSession.output() }}
				<form method="POST" action="/admin/products/{{ product.id }}/links/create">
					<div class="row g-2 align-items-end mb-3">
						<div class="col-sm-6 col-lg">
							Kategori :
						</div>
						<div class="col-sm-6 col-lg">
							<select class="form-select" id="category_id">
							{% for id, category in categories %}
								<option value="{{ id }}">{{ category['name'] }}</option>
							{% endfor %}
							</select>
						</div>
						<div class="col-sm-6 col-lg">
							Produk :
						</div>
						<div class="col-sm-6 col-lg">
							<select class="form-select" name="product_id">
							{% for nomination in categories[defaultCategory]['products'] %}
								<option value="{{ nomination.id }}">{{ nomination.name }}</option
							{% endfor %}
							</select>
						</div>
						<div class="col-sm-6 col-lg">
							<button type="submit" class="btn btn-primary"><i class="fa-solid fa-user-plus"></i> TAMBAH</button>
						</div>
					</div>
				</form>
				<div class="table-responsive">
					<table class="table table-striped align-middle">
						<thead>
							<tr>
								<th class="text-center" width="5%"><b>No</b></th>
								<th class="text-center"><b>Kategori</b></th>
								<th class="text-center"><b>Produk</b></th>
								<th class="text-center"><b>#</b></th>
							</tr>
						</thead>
						<tbody>
						{% for linkedProduct in linkedProducts %}
							<tr>
								<td class="text-end">{{ linkedProduct.rank }}</td>
								<td>{{ linkedProduct.category.name }}</td>
								<td>{{ linkedProduct.name }} ({{ linkedProduct.stockUnit }})</td>
								<td class="text-center">
									<a href="javascript:void(0)" data-product-id="{{ product.id }}" data-linked-product-id="{{ linkedProduct.id }}" class="delete"><i class="fa-regular fa-trash-can fa-2x"></i></a>
								</td>
							</tr>
						{% elsefor %}
							<tr>
								<td colspan="4"><i>Belum ada produk terkait</i></td>
							</tr>
						{% endfor %}
						</tbody>
					</table>
				</div>
				{% if page.last > 1 %}
				<nav aria-label="Halaman">
					<ul class="pagination pagination-sm flex-wrap mb-0">
						{% for i in pages %}
						{% if i == page.current %}
						<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
						{% else %}
						<li class="page-item"><a class="page-link" href="/admin/products/{{ product.id }}/links{% if i > 1 %}/index/page:{{ i }}{% endif %}">{{ i }}</a></li>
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
	let categories = {{ categories | json_encode }}, items = document.querySelectorAll('.delete'), i = items.length, category_id = document.getElementById('category_id'), product_id = document.querySelector('[name=product_id]');
	for ( ; i--; ) {
		let item = items[i];
		item.onclick = () => {
			if (confirm('Anda yakin menghapus data ini ?')) {
				let form = document.createElement('form');
				form.method = 'POST',
				form.action = '/admin/products/' + item.dataset.productId + '/links/' + item.dataset.linkedProductId + '/delete'{% if page.current > 1%} + '?page=' + {{ page.current }}{% endif %},
				document.body.appendChild(form),
				form.submit()
			}
		}
	}
	category_id.onchange = () => {
		let new_options = '';
		categories[category_id.value].products.forEach(function(product) {
			new_options += '<option value="' + product.id + '">' + product.name + '</option>';
		});
		product_id.innerHTML = new_options;
	};
</script>
