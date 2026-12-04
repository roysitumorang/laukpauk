<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/provinces/update/{{ province.id }}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}">Update Propinsi {{ province.name }}</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/provinces{% if page.current > 1 %}/index/page:{{ page.current }}{% endif %}">Daftar Propinsi</a></li>
			<li class="breadcrumb-item active" aria-current="page">Update Propinsi {{ province.name }}</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Daftar Propinsi</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_province', ['activeTab': activeTab]) }}
		<div class="tab-content">
			<div id="provinces" class="tab-pane active">
				{{ partial('partials/form_province', ['action': '/admin/provinces/update/' ~ province.id, 'province': province, 'pages': pages, 'page': page, 'provinces': provinces]) }}
			</div>
		</div>
	</div>
	</div>
</div>
