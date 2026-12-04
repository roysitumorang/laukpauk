<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/settings/create{% if page.current > 1 %}/page:{{ page.current }}{% endif %}">Update Setting</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/settings{% if page.current > 1 %}/index/page:{{ page.current }}{% endif %}">Daftar Setting</a></li>
			<li class="breadcrumb-item active" aria-current="page">Update Setting</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Update Setting</h2>
</div>
<div class="card-body">
		<p style="margin-left:5px"><i class="fa-solid fa-square-plus"></i>&nbsp;<a href="/admin/settings/create{% if page.current > 1 %}/page:{{ page.current }}{% endif %}" class="new">Tambah Setting</a></p>
	{{ partial('partials/form_setting', ['action': '/admin/settings/update/' ~ setting.id, 'setting': setting, 'pages': pages, 'page': page, 'settings': settings]) }}
	</div>
</div>
