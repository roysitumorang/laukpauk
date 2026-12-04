<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/posts">Konten</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Konten</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Konten</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<form method="POST" action="/admin/posts" enctype="multipart/form-data">
		{% for post in posts %}
		<div class="row g-2 align-items-end mb-3">
			<div class="col-sm-6 col-lg">
				{{ post.subject }} :
			</div>
			<div class="col-sm-6 col-lg">
				<textarea class="form-control" name="body[{{ post.id }}]" rows="10" placeholder="{{ post.subject }}">{{ post.body }}</textarea>
			</div>
		</div>
		{% endfor %}
		<button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button>
	</form>
	</div>
</div>
