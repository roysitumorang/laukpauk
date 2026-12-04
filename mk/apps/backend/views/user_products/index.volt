<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/users/{{ user.id }}/products{% if page.current > 1%}/index/page:{{ page.current }}{% endif %}">Produk</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/users">Daftar Member</a></li>
			<li class="breadcrumb-item"><a href="/admin/users/{{ user.id }}">{{ user.name }}</a></li>
			<li class="breadcrumb-item active" aria-current="page">Produk</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Produk {{ user.name }}</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_user', ['user': user, 'expand': 'products']) }}
		<div class="tab-content">
			<div id="user_products" class="tab-pane active">
				{{ flashSession.output() }}
				<form method="POST" action="/admin/users/{{ user.id }}/products/create">
					<div class="row g-2 align-items-end mb-3">
						<div class="col-sm-6 col-lg">
							<b>Kategori :</b>
						</div>
						<div class="col-sm-6 col-lg">
							{% if userProduct.id %}
							{{ userProduct.product.category.name }}
							{% else %}
							<select class="form-select" id="category_id">
								{% for category in categories %}
								<option value="{{ category.id }}"{% if userProduct.product and category.id == userProduct.product.category.id %} selected{% endif %}>{{ category.name }}</option>
								{% endfor %}
							</select>
							{% endif %}
						</div>
						<div class="col-sm-6 col-lg">
							<b>Produk :</b>
						</div>
						<div class="col-sm-6 col-lg">
							{% if userProduct.id %}
							{{ userProduct.product.name }} ({{ userProduct.product.stockUnit }})
							{% else %}
							<select class="form-select" name="product_id" id="product_id">
								{% for product in currentProducts %}
								<option value="{{ product.id }}"{% if product.id == userProduct.productId %} selected{% endif %}>{{ product.name }} ({{ product.stockUnit }})</option>
								{% endfor %}
							</select>
							{% endif %}
						</div>
					</div>
					<div class="row g-2 align-items-end mb-3">
						<div class="col-sm-6 col-lg">
							<b>Harga :</b>
						</div>
						<div class="col-sm-6 col-lg">
							<input class="form-control" type="text" name="price" value="{{ userProduct.price }}" placeholder="Harga">
						</div>
						<div class="col-sm-6 col-lg">
							<b>Stok :</b>
						</div>
						<div class="col-sm-6 col-lg">
							<input class="form-control" type="text" name="stock" value="{{ userProduct.stock }}" placeholder="Stok">
						</div>
						<div class="col-sm-6 col-lg">
							<button type="submit" class="btn btn-primary"><i class="fa-solid fa-square-plus"></i> Tambah</button>
						</div>
					</div>
				</form>
				<form method="GET" action="/admin/users/{{ user.id }}/products/index" id="search">
					<div class="mb-3">
						<input class="form-control" type="text" name="keyword" value="{{ keyword }}" placeholder="Cari">
						<button type="submit" class="btn btn-primary"><i class="fa-solid fa-magnifying-glass"></i> Cari</button>
						{% if userProducts %}
							<a type="button" href="/admin/users/{{ user.id }}/products/update{% if page.current > 1 %}/page:{{ page.current }}{% endif %}" class="btn btn-primary"><i class="fa-solid fa-pencil"></i> Update Harga &amp; Stok</a>
						{% endif %}
					</div>
				</form>
				<div class="table-responsive">
					<table class="table table-striped align-middle">
						<thead>
							<tr>
								<th class="text-center" width="5%"><b>No</b></th>
								<th class="text-center"><b>Kategori</b></th>
								<th class="text-center"><b>Produk</b></th>
								<th class="text-center"><b>Harga</b></th>
								<th class="text-center"><b>Stok</b></th>
								<th class="text-center"><b>#</b></th>
							</tr>
						</thead>
						<tbody>
						{% for userProduct in userProducts %}
							<tr>
								<td class="text-end">{{ userProduct.rank }}</td>
								<td>{{ userProduct.category }}</td>
								<td>{{ userProduct.name }} ({{ userProduct.stockUnit }})</td>
								<td>Rp. {{ userProduct.price | number_format(0, ',', '.') }}</td>
								<td class="text-center">{{ userProduct.stock }}</td>
								<td class="text-center">
									{% if userProduct.price %}
									<a href="javascript:void(0)" data-user-id="{{ user.id }}" data-id="{{ userProduct.productId }}" data-published="{{ userProduct.published }}" class="publish">
									{% endif %}
									<i class="fa-solid fa-eye{% if !userProduct.published %}-slash{% endif %} fa-2x"></i>
									{% if userProduct.price %}
									</a>
									{% endif %}
									<a href="javascript:void(0)" data-user-id="{{ user.id }}" data-id="{{ userProduct.productId }}" class="delete" title="Hapus"><i class="fa-regular fa-trash-can fa-2x"></i></a>
								</td>
							</tr>
						{% elsefor %}
							<tr>
								<td colspan="6"><i>Belum ada produk</i></td>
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
						<li class="page-item"><a class="page-link" href="/admin/users/{{ user.id }}/products{% if i > 1 %}/index{% if keyword %}/keyword:{{ keyword }}{% endif %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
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
        let products = {{ products | json_encode }}, category = document.getElementById('category_id'), product = document.getElementById('product_id'), stock_unit = document.getElementById('stock_unit'), search = document.getElementById('search'), url = search.action, replacement = {' ': '+', ':': '', '\/': ''};
	for (let items = document.querySelectorAll('.delete'), i = items.length; i--; ) {
		let item = items[i];
		item.onclick = () => {
			if (confirm('Anda yakin menghapus data ini ?')) {
				let form = document.createElement('form');
				form.method = 'POST',
				form.action = '/admin/users/' + item.dataset.userId + '/products/' + item.dataset.id + '/delete?next={{ next }}',
				document.body.appendChild(form),
				form.submit()
			}
		}
	}
	for (let items = document.querySelectorAll('.publish'), i = items.length; i--; ) {
		let item = items[i];
		items[i].onclick = () => {
			let form = document.createElement('form');
			form.method = 'POST',
			form.action = '/admin/users/' + item.dataset.userId + '/products/' + item.dataset.id + '/' + (item.dataset.published == 1 ? 'unpublish' : 'publish') + '?next={{ next }}',
			document.body.appendChild(form),
			form.submit()
		}
	}
        category.onchange = () => {
                let current_products = products[category.value], new_options = '';
                for (let i in current_products) {
                        new_options += '<option value="' + current_products[i].id + '">' + current_products[i].name + ' (' + current_products[i].stockUnit + ')</option>'
                }
                product.innerHTML = new_options,
                stock_unit.innerText = current_products[0].stockUnit,
                product.onchange = () => {
                        for (let i in current_products) {
                                if (current_products[i].id == product.value) {
                                        stock_unit.innerText = current_products[i].stockUnit;
                                        break;
                                }
                        }
                }
        }
	search.addEventListener('submit', event => {
		event.preventDefault();
		if (search.keyword.value) {
			url += '/keyword:' + search.keyword.value.trim().replace(/ |:|\//g, match => {
				return replacement[match];
			});
		}
		location.href = url;
	}, false)
</script>
