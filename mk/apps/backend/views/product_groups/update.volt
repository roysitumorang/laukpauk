<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/product_groups/{{ productGroup.id }}/update">Edit Group Produk</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/product_groups">Group Produk</a></li>
			<li class="breadcrumb-item active" aria-current="page">Edit</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Edit Group Produk</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_product_group', ['expand': 'group']) }}
		<div class="tab-content">
			<div id="group" class="tab-pane active">
				{{ partial('partials/form_product_group', ['action': '/admin/product_groups/update/' ~ productGroup.id ~ '?next=' ~ next, 'expand': group]) }}
			</div>
		</div>
	</div>
</div>
</div>
