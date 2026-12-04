<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/products/merchants/{{ product.id }}{% if pagination.current > 1 %}/page:{{ pagination.current }}{% endif %}">Daftar Merchant</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/products">Daftar Produk</a></li>
			<li class="breadcrumb-item"><a href="/admin/products/{{ product.id }}">{{ product.name }} {{ product.stockUnit }}</a></li>
			<li class="breadcrumb-item active" aria-current="page">Daftar Merchant</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Daftar Merchant Produk {{ product.name }} {{ product.stockUnit }}</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_product', ['expand': 'merchants']) }}
		<div class="tab-content">
			<div id="merchants" class="tab-pane active">
				{{ flashSession.output() }}
				<div class="table-responsive">
					<table class="table table-striped align-middle">
						<thead>
							<tr>
								<th width="25">No</th>
								<th>Merchant</th>
							</tr>
						</thead>
						<tbody>
						{% for user in users %}
							<tr>
								<td class="text-end">{{ user.rank }}</td>
								<td>{{ user.company }}</td>
							</tr>
						{% elsefor %}
							<tr>
								<td colspan="2"><i>Belum ada merchant</i></td>
							</tr>
						{% endfor %}
						</tbody>
					</table>
				</div>
				{% if pagination.last > 1 %}
				<nav aria-label="Halaman">
					<ul class="pagination pagination-sm flex-wrap mb-0">
						{% for i in pages %}
						{% if i == pagination.current %}
						<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
						{% else %}
						<li class="page-item"><a class="page-link" href="/admin/products/merchants/{{ product.id }}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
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
